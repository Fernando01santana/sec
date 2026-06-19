package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	user := r.URL.Query().Get("user")

	fmt.Fprintf(w, "Hello %s", user)
}

func main() {
	http.HandleFunc("/", handler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
