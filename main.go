package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

var version = "dev"

func main() {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           http.HandlerFunc(serveHTTP),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

func serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/info" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := json.Marshal(map[string]string{"name": "demo-app", "version": version})
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
}
