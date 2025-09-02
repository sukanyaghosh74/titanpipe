from titan import Client
import argparse

parser = argparse.ArgumentParser()
parser.add_argument('--dataset', required=True)
parser.add_argument('--version', required=True)
args = parser.parse_args()

c = Client(catalog_url="http://localhost:8080", sampler_url="http://localhost:9090")
ds = c.open(args.dataset, args.version)

for batch in ds.batched_random(batch_size=512, prefetch=8):
    print("Train step on batch shape:", batch.shape)
