package main

import (
"fmt"
"log"
"net/http"
)

// Handler function for the root path
func helloHandler(w http.ResponseWriter, r *http.Request) {
// Basic input validation
if r.Method != http.MethodGet {
http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
return
}
fmt.Fprintln(w, "Hello, World! This is a Go HTTP server.")
}

func main() {
// Register handler
http.HandleFunc("/", helloHandler)

// Start server on port 8080
fmt.Println("Server running at http://localhost:8080/")
if err := http.ListenAndServe(":8080", nil); err != nil {
log.Fatalf("Server failed: %v", err)
}
}
