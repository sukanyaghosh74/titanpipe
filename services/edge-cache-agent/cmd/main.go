package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Starting Edge Cache Agent on :10080...")
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("# HELP titan_edge_cache_requests_total Total requests\n# TYPE titan_edge_cache_requests_total counter\ntitan_edge_cache_requests_total 0\n"))
	})
	// TODO: Add /cache endpoint for sample lookup
	log.Fatal(http.ListenAndServe(":10080", nil))
}
