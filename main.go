package main

import (
	"log"
	"net/http"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from GistBook"))
}

func showGist(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("sample gist"))
}

func createGist(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("show a form for capturing gist from the user"))
}

func main() {

	// based on whether a path ends with a trailing slash or not
	// if path does not end in /: it will exactly matches the pattern in full
	// when a path ends with /: it is called subtree path patterns

	// to prevent catch all pattern: use /{$}

	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", home) // using {$} to prevent catch all behavior
	mux.HandleFunc("/gist/show", showGist)
	mux.HandleFunc("/gist/create", showGist)

	log.Print("starting server on: 4000")

	// err := http.ListenAndServe(":4000", mux)
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
