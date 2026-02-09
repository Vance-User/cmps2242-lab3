package main

import (
	"log"
	"net/http"
	"time"
)

// Home route handler
func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Shapes API"))
}

// Health route handler
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running"))
}

// About route handler (NAME ONLY)
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Vance"))
}

// Time route handler
func timeHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now().Format(time.RFC1123)
	w.Write([]byte(now))
}

// Custom route: greeting
func greetingHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from Vance!"))
}

func main() {
	// create a router
	mux := http.NewServeMux()

	// add routes
	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/about", aboutHandler)
	mux.HandleFunc("/time", timeHandler)
	mux.HandleFunc("/greeting", greetingHandler)

	// start the server
	log.Println("Listening on port 4000")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
