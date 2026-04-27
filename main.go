package main

import (
	"log"
	"net/http"
)

func main() {
	store, err := NewSQLiteStore("urls.db")
	if err != nil {
		log.Fatalf("DB error: %v", err)
	}

	handler := NewHandler(store)

	http.HandleFunc("/shorten", handler.Shorten)
	http.HandleFunc("/", handler.Redirect)

	log.Println("Server running at http://localhost:8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}