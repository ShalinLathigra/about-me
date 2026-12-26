package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Hello World")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", testGet)
	// log.Println("Listening on :8080")
	http.ListenAndServe(":8080", mux)
}

func testGet(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "<h1>Test Log</h1>")
	fmt.Println("Hello World")
}
