package main

import (
	_ "embed"
	"flag"
	"html/template"
	"log"
	"net/http"
)

//go:embed index.html
var indexHTML string

var indexTmpl = template.Must(template.New("index").Parse(indexHTML))

// page is the data that index.html renders.
type page struct {
	Entries []Entry // newest first
}

// handler serves the guestbook page at GET /, with the entries from store.
func handler(store *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, http.StatusOK, page{Entries: store.List()})
	})
	return mux
}

// render writes the page with the given status.
func render(w http.ResponseWriter, status int, p page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := indexTmpl.Execute(w, p); err != nil {
		log.Printf("rendering the page: %v", err)
	}
}

func main() {
	dataPath := flag.String("data", "guestbook.jsonl", "path of the data file")
	flag.Parse()
	store, err := Open(*dataPath)
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(http.ListenAndServe("localhost:8080", handler(store)))
}
