package api

import "net/http"

func CreateDataset(w http.ResponseWriter, r *http.Request) {
	// TODO: Parse body, create dataset in DB
	w.Write([]byte("[STUB] Dataset created"))
}

func CreateVersion(w http.ResponseWriter, r *http.Request) {
	// TODO: Parse body, create version/manifest
	w.Write([]byte("[STUB] Version created"))
}

func GetManifest(w http.ResponseWriter, r *http.Request) {
	// TODO: Fetch manifest by dataset/version
	w.Write([]byte("[STUB] Manifest fetched"))
}

func ResolveChunk(w http.ResponseWriter, r *http.Request) {
	// TODO: Resolve chunk by sha256
	w.Write([]byte("[STUB] Chunk resolved"))
}
