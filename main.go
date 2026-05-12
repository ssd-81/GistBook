package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from GistBook"))
}

func showGist(w http.ResponseWriter, r *http.Request) {
	// retrive id from the url path
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	msg := fmt.Sprintf("Display a specific gist with id : %d", id)
	w.Write([]byte(msg))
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
	mux.HandleFunc("GET /{$}", home) // using {$} to prevent catch all behavior
	// mux.HandleFunc("/gist/show", showGist)
	mux.HandleFunc("POST /gist/create", createGist)
	mux.HandleFunc("GET /gist/view/{id}", showGist)

	// ... wildcard
	// wildcard (...) is same as subtree path, but we can also capture the path in a variable
	mux.HandleFunc("/gist/testing/{path...}", showGist)

	log.Print("starting server on: 4000")

	// err := http.ListenAndServe(":4000", mux)
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
