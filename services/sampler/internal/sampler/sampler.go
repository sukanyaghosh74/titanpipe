package sampler

// TODO: Implement prefetch, streaming, seeded sampling, edge cache integration.

func StreamBatch(jobID string, batchSpec interface{}) ([]byte, error) {
	// Stub: return dummy batch
	return []byte("[STUB] batch data"), nil
}

func GetSample(seed, idx int) ([]byte, error) {
	// Stub: return dummy sample
	return []byte("[STUB] sample data"), nil
}
