package shardmgr

// TODO: Implement reproducible shuffling, shard assignment, ephemeral locking.

func AssignShards(dataset, version string, numShards, seed int) ([]string, error) {
	// Stub: return dummy shard URLs
	return []string{"s3://titan-data/shard1", "s3://titan-data/shard2"}, nil
}
