package store

// TODO: Define Postgres models for Dataset, Version, Manifest, Chunk, Provenance

type Dataset struct {
	ID   int64
	Name string
	Owner string
	Description string
}

type Version struct {
	ID        int64
	DatasetID int64
	Tag       string
	ManifestID int64
}

type Manifest struct {
	ID        int64
	DatasetID int64
	Chunks    []Chunk
}

type Chunk struct {
	ID       int64
	Sha256   string
	Size     int64
	Location string
}

type Provenance struct {
	ID        int64
	ChunkID   int64
	AgentID   string
	Timestamp string
	Source    string
}
