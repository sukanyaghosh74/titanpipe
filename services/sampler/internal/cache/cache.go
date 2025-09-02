package cache

// TODO: Implement prefetch, LRFU eviction, edge cache lookup.

func Lookup(chunkID string) ([]byte, bool) {
	// Stub: always miss
	return nil, false
}
