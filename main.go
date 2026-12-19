package main

import (
	"fmt"
	"log"
	"net/http"
)

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello")
	})
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe("localhost:8080", handler()))
}
