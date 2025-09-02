package main

import (
	"log"
	"net/http"
)

func main() {
	log.Println("Starting Sampler on :9090...")
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("# HELP titan_sampler_requests_total Total requests\n# TYPE titan_sampler_requests_total counter\ntitan_sampler_requests_total 0\n"))
	})
	// TODO: Start gRPC server for StreamBatch, GetSample
	log.Fatal(http.ListenAndServe(":9090", nil))
}
