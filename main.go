package main

import (
	"fmt"
	"net/http"
	"os"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from Go on Render 🚀")
}

func main() {
	http.HandleFunc("/", handler)

	// Render kasih PORT lewat environment variable
	port := os.Getenv("PORT")
	if port == "" {
		port = "10000" // fallback default
	}

	fmt.Println("Server running on port " + port)
	http.ListenAndServe(":"+port, nil)
}
