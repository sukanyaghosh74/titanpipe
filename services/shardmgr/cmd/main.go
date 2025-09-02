package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Starting Shard Manager on :8081...")
	http.HandleFunc("/api/v1/shards", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("[STUB] GET /api/v1/shards?dataset=...&version=...&num_shards=...&seed=..."))
	})
	log.Fatal(http.ListenAndServe(":8081", nil))
}
