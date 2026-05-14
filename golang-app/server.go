package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)


func handler(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()
	fmt.Fprintf(w, "Hello from inside of the container\n")
	fmt.Fprintf(w, "Time: %s\n", time.Now().String())
	fmt.Fprintf(w, "Hostname: %s\n", hostname)
	fmt.Fprintf(w, "Path: %s\n", r.URL.Path)
}


func main() {
	http.HandleFunc("/", handler)
	log.Println("🚀 Server running on :8080 inside container")
	log.Fatal(http.ListenAndServe(":8080", nil))
}