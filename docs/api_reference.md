# TitanPipe API Reference

---

## Catalog REST API

### POST /api/v1/datasets
Create a dataset.
```json
{
  "name": "mydataset",
  "owner": "team-a",
  "description": "..."
}
```

### POST /api/v1/datasets/{name}/versions
Create a version/manifest.
```json
{
  "tag": "2025-09-01",
  "manifest": { ... }
}
```

### GET /api/v1/datasets/{name}/versions/{tag}
Fetch manifest.

### POST /api/v1/chunks/resolve
Resolve chunk by sha256.
```json
{
  "sha256": "..."
}
```

---

## Shard Manager API

### GET /api/v1/shards?dataset=mydataset&version=2025-09-01&num_shards=64&seed=12345
Returns shard descriptors (URLs, assignments).

---

## Sampler gRPC API

```protobuf
service Sampler {
  rpc StreamBatch(StreamRequest) returns (stream BatchMessage);
  rpc GetSample(GetSampleRequest) returns (Sample);
}
```

---

## Ingest CLI

```
titan-ingest --source /path/to/data --dataset mydataset --version 2025-09-01 --s3-endpoint http://minio:9000 --bucket titan-data --catalog http://catalog:8080 --concurrency 8 --chunk-size 128MB --validators default,pii
```

---

## Python SDK

```python
from titan import Client
c = Client(catalog_url="http://localhost:8080", sampler_url="http://localhost:9090")
ds = c.open("mydataset", "2025-09-01")
for batch in ds.batched_random(batch_size=512, prefetch=8):
    train_step(batch)
```
