package main

import (
	_ "embed"
	"flag"
	"html/template"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"
)

// maxBodyBytes is the largest form body that POST /entries reads.
const maxBodyBytes = 16 << 10

//go:embed index.html
var indexHTML string

var indexTmpl = template.Must(template.New("index").Parse(indexHTML))

// page is the data that index.html renders.
type page struct {
	Entries []Entry // newest first
	Error   string  // shown above the form when a post was rejected
	Name    string  // the name to fill the form with
	Message string  // the message to fill the form with
}

// handler serves the guestbook page at GET / and takes new entries at
// POST /entries. A valid post adds the entry to store and redirects to the
// page. An invalid one shows the page again with status 400, an error and the
// visitor's input.
func handler(store *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, http.StatusOK, page{Entries: store.List()})
	})
	mux.HandleFunc("POST /entries", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		name := strings.TrimSpace(r.PostForm.Get("name"))
		message := strings.TrimSpace(strings.ReplaceAll(r.PostForm.Get("message"), "\r\n", "\n"))
		if msg := validate(name, message); msg != "" {
			render(w, http.StatusBadRequest, page{Entries: store.List(), Error: msg, Name: name, Message: message})
			return
		}
		if _, err := store.Add(name, message); err != nil {
			log.Printf("adding an entry: %v", err)
			http.Error(w, "The entry could not be saved.", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})
	return mux
}

// validate checks a name and message that have already been trimmed. It
// returns what is wrong, as a sentence for the visitor, or "" if both are fine.
func validate(name, message string) string {
	switch {
	case name == "":
		return "Please enter your name."
	case utf8.RuneCountInString(name) > 50:
		return "The name can have at most 50 characters."
	case message == "":
		return "Please enter a message."
	case utf8.RuneCountInString(message) > 500:
		return "The message can have at most 500 characters."
	}
	return ""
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
