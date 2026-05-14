# Building a Container Runtime from Scratch

> Understanding how Docker and runc really work by implementing the core primitives

## The Realization

While running Docker commands, I wanted to understand what happens under the hood. How does a container actually work? This repo is my journey demystifying containers by building a minimal container runtime in ~100 lines of Go.

## Key Concepts

### Why Containers are Linux-Only

Containers aren't magic—they're just Linux processes using three kernel features:

1. **Namespaces** - Isolate what a process can see (PIDs, network, mounts, hostname)
2. **Cgroups** - Limit what a process can use (CPU, memory, PIDs)
3. **Chroot** - Change the root filesystem to create an isolated environment

These features don't exist on macOS or Windows, which is why Docker Desktop uses a Linux VM under the hood.

### The Go Advantage

Go compiles to a **static binary** with no external dependencies. This makes it perfect for containers:
- No runtime needed (unlike Python/Node.js)
- No shared libraries to bundle
- Just copy the binary into a rootfs and run it

I tried this with FastAPI first, but bundling Python + libraries + dependencies required... Docker itself. Chicken-and-egg problem! So I pivoted to Go.

## What This Does

This runtime creates an isolated container that:
- ✅ Has its own hostname (`isolated-container`)
- ✅ Has its own process tree (app runs as PID 1)
- ✅ Has its own filesystem root
- ✅ Is limited to 20 processes max (cgroup)
- ✅ Can't see or affect host processes

## Project Structure

```
.
├── main.go                      # Container runtime (~100 lines)
├── golang-app/
│   └── server.go                # Simple HTTP server
├── scripts/
│   └── build-golang-rootfs.sh   # Builds static binary + rootfs
└── rootfs-golang/               # Isolated filesystem (generated)
    └── app                      # Static Go binary
```

## How It Works

### 1. Build the Rootfs
```bash
./scripts/build-golang-rootfs.sh
```
This creates a minimal filesystem with just the Go binary.

### 2. Run on Linux (via Colima on macOS)
Since I'm on macOS, I SSH into a Colima VM that has a Linux kernel:

```bash
# On macOS: copy files to Colima VM
colima ssh

# Inside VM: run the container
cd /path/to/container-runtime
sudo go run main.go run /app
```

### 3. The Magic Happens

```
[Host] go run main.go run /app
  ↓
[Runtime] Creates namespaces (PID, UTS, Mount)
  ↓
[Runtime] Forks itself with 'child' argument
  ↓
[Child] Sets up cgroups, chroot, hostname
  ↓
[Child] Mounts /proc
  ↓
[Child] Executes /app (the Go server)
  ↓
[Server] Runs on :8080 inside isolated environment
```

## The Code Breakdown

### Namespaces (Isolation)
```go
cmd.SysProcAttr = &syscall.SysProcAttr{
    Cloneflags: syscall.CLONE_NEWUTS |  // Own hostname
                syscall.CLONE_NEWPID |  // Own PID namespace
                syscall.CLONE_NEWNS,    // Own mount namespace
}
```

### Cgroups (Resource Limits)
```go
os.WriteFile("/sys/fs/cgroup/my-container/pids.max", []byte("20"), 0700)
```

### Chroot (Filesystem Isolation)
```go
syscall.Chroot("rootfs-golang")
os.Chdir("/")
```

## Testing It

Once running, from another terminal:
```bash
# On host
colima ssh

# Inside VM
curl localhost:8080
# Output: Hello from inside of the container
#         Hostname: isolated-container
```

The server thinks it's the only process (PID 1) in a machine called `isolated-container`!

## Key Learnings

1. **Containers are not VMs** - They're regular Linux processes with fancy isolation
2. **Docker is a wrapper** - It orchestrates these syscalls (via runc) + adds networking, layers, registries
3. **Linux-only by design** - You need the Linux kernel for namespaces/cgroups
4. **Static binaries FTW** - Go/Rust make containerization trivial vs interpreted languages
5. **macOS development** - Use Colima/Lima to get a real Linux kernel

## Why This Matters

Understanding this demystifies:
- Why Dockerfiles need base images (you need a filesystem)
- Why containers start fast (no VM boot, just a fork + isolation)
- Why Docker Desktop is heavy on Mac (it's running a hidden Linux VM)
- How tools like runc, containerd, and Docker relate

## Running It Yourself

**Requirements:**
- Linux kernel (use Colima on macOS: `colima start`)
- Go installed
- Root privileges (for namespaces/cgroups)

**Steps:**
```bash
# 1. Build the rootfs
./scripts/build-golang-rootfs.sh

# 2. Run the container (on Linux)
sudo go run main.go run /app

# 3. Test it
curl localhost:8080
```

## What's Missing (vs Real Docker)

This is educational, not production-ready. Real container runtimes add:
- Network namespaces (our container shares host network)
- Overlay filesystems (layered images)
- Image management and registries
- User namespaces (run as non-root safely)
- Seccomp filters (syscall restrictions)
- Proper error handling and cleanup

## Resources

- [Linux Namespaces Man Page](https://man7.org/linux/man-pages/man7/namespaces.7.html)
- [Cgroups Documentation](https://www.kernel.org/doc/Documentation/cgroup-v2.txt)
- [Chroot Explained](https://man7.org/linux/man-pages/man2/chroot.2.html)
- [runc Source Code](https://github.com/opencontainers/runc)

---

Built to understand, not to replace Docker. But now I get it! 🐳
# container-runtime
# container-runtime
