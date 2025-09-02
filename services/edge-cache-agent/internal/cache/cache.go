package cache

// TODO: Implement LRFU eviction, prefetch, disk cache, metrics.

func Lookup(chunkID string) ([]byte, bool) {
	// Stub: always miss
	return nil, false
}
