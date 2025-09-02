import time
import numpy as np

class Dataset:
    def __init__(self, name, version, manifest, client):
        self.name = name
        self.version = version
        self.manifest = manifest
        self.client = client

    def batched_random(self, batch_size, prefetch=4, sampler_url=None):
        # TODO: Use sampler_url or self.client.sampler_url
        for i in range(3):  # stub: yield 3 batches
            batch = np.random.rand(batch_size, 224, 224, 3).astype(np.float32)
            time.sleep(0.1)
            yield batch

    def snapshot(self):
        return self.manifest.get('id', 'manifest-123')

    def download_sample(self, idx, out_dir):
        # TODO: Download sample from sampler or edge cache
        pass
