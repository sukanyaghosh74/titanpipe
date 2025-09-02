package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Starting Catalog service on :8080...")
	http.HandleFunc("/api/v1/datasets", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("[STUB] POST /api/v1/datasets"))
	})
	http.HandleFunc("/api/v1/datasets/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("[STUB] GET/POST /api/v1/datasets/{name}/versions"))
	})
	http.HandleFunc("/api/v1/chunks/resolve", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("[STUB] POST /api/v1/chunks/resolve"))
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
