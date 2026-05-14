//go:build linux

package main

import (
	"fmt"           // For formatted output
	"os"            // For file system and process operations
	"os/exec"       // For executing external commands
	"path/filepath" // For manipulating file paths
	"strconv"       // For string conversions
	"syscall"       // For low-level Linux system calls
)

// Entry point of our container runtime
func main() {
	// We check the first argument to determine if we are the "host" or the "container child"
	switch os.Args[1] {
	case "run":
		// This is the command the user runs: go run main.go run /app
		run()
	case "child":
		// This is called internally by run() after creating namespaces
		child()
	default:
		panic("usage: go run main.go run <command>")
	}
}

func run() {
	fmt.Printf("Running %v as %d\n", os.Args[2:], os.Getpid())

	// We execute /proc/self/exe (this binary) with the argument 'child'
	// This allows the child process to run inside the newly created namespaces
	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)

	// Connect the container's input/output to our current terminal
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// CLONE_NEWUTS: Isolate Hostname
	// CLONE_NEWPID: Isolate Process IDs (the server becomes PID 1)
	// CLONE_NEWNS:  Isolate Mount points
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: uintptr(syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS),
	}

	// Run the child and wait for it to finish
	if err := cmd.Run(); err != nil {
		fmt.Printf("Error running child: %v\n", err)
		os.Exit(1)
	}
}

func child() {
	fmt.Printf("Running child %v as %d\n", os.Args[2:], os.Getpid())

	// 1. Setup Resource Limits (Cgroups)
	setupCgroups()

	// 2. Set Hostname (requires CLONE_NEWUTS)
	must(syscall.Sethostname([]byte("isolated-container")))

	// 3. Setup Chroot
	// We use the rootfs-golang directory created by your build script
	rootfs := "rootfs-golang"

	// Ensure /proc exists inside the rootfs so we can mount the proc filesystem
	must(os.MkdirAll(filepath.Join(rootfs, "proc"), 0755))

	// Change the root of the process to the rootfs directory
	must(syscall.Chroot(rootfs))

	// Change directory to / (important after chroot)
	must(os.Chdir("/"))

	// 4. Mount Proc
	// We mount proc so that the Go server (and tools like ps) can see the container's PID 1.
	// We use flags for security: noexec, nosuid, nodev.
	must(syscall.Mount("proc", "/proc", "proc", syscall.MS_NOEXEC|syscall.MS_NOSUID|syscall.MS_NODEV, ""))

	// Use defer to ensure we unmount even if the server crashes
	defer syscall.Unmount("/proc", 0)

	// 5. Execute the Go Server
	// os.Args[2] will be "/app" based on your build script output
	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the server inside the isolated environment
	if err := cmd.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func setupCgroups() {
	// Using the unified hierarchy (cgroup v2) is standard on modern Linux
	cgroups := "/sys/fs/cgroup"
	containerGroup := filepath.Join(cgroups, "my-container")

	// Create the cgroup directory. Ignore error if it already exists.
	_ = os.Mkdir(containerGroup, 0755)

	// Limit the number of processes to 20 to prevent fork bombs
	must(os.WriteFile(filepath.Join(containerGroup, "pids.max"), []byte("20"), 0700))
	// Add this process to the cgroup
	must(os.WriteFile(filepath.Join(containerGroup, "cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0700))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
