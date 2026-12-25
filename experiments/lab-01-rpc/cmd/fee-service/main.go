package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/fees", feeHandler)

	server := &http.Server{
		Addr:              "127.0.0.1:8081",
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Println("Fee service listening on", server.Addr)
	log.Fatal(server.ListenAndServe())

}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	_, err := fmt.Fprintln(w, "UP")

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
