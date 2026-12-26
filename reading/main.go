package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", testApi)
	http.ListenAndServe(":8080", mux)
}

func testApi(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("%+v\n", r)
	fmt.Fprintln(w, "<h1>Test Api</h1><button hx-get=\"/api/reading/review-name.html\" hx-swap=\"outerHTML\">Test</button>")
}
