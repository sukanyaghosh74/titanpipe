# TitanPipe: Scalable Data Pipeline for Petabyte Training

## Overview
TitanPipe is an end-to-end data ingestion, catalog, and serving stack designed for high-throughput, low-latency, and reproducible training data pipelines at petabyte scale. It includes ingestion, catalog, sharding, sampling, edge caching, monitoring, Python SDK, and full infra for local and k8s deployment.

---

## Features
- **Ingest**: High-speed, validated, deduplicated chunked data ingestion to S3/MinIO
- **Catalog**: Metadata, manifest, and chunk tracking with deduplication and versioning
- **Shard Manager**: Balanced, reproducible sharding for distributed training
- **Sampler**: High-throughput, low-latency batch/sample serving (gRPC/HTTP)
- **Edge Cache Agent**: Local SSD/NVMe cache for fast sample access
- **Python SDK**: Easy integration with PyTorch and training workflows
- **Monitoring**: Prometheus metrics, Grafana dashboards
- **Infra**: Docker Compose for local dev, Helm/Terraform for k8s/cloud

---

## Quickstart (Local Dev)

### 1. Clone and Setup
```sh
git clone <repo-url> titanpipe
cd titanpipe
```

### 2. Start Dev Stack
```sh
make dev
# or
cd infra && docker-compose up --build
```

This launches:
- MinIO (S3-compatible)
- Postgres
- Catalog service
- Ingest service
- Sampler
- (Optional) Edge cache agent

### 3. Generate Synthetic Data
```sh
python tools/data-gen/generate.py --output /tmp/synth_data --num 10000 --type images
```

### 4. Ingest Data
```sh
./bin/titan-ingest --source /tmp/synth_data --dataset mydataset --version 2025-09-01 --s3-endpoint http://minio:9000 --bucket titan-data --catalog http://catalog:8080 --concurrency 4 --chunk-size 128MB --validators default
```

### 5. Train Example (Python SDK)
```sh
cd sdk/python
pip install -e .
python examples/train_example.py --dataset mydataset --version 2025-09-01
```

---

## End-to-End Smoke Test

Run the e2e test to validate the full pipeline:
```sh
pytest tests/e2e/test_end_to_end.py
```

---

## Extending to Production
- See `docs/architecture.md` for scaling, autoscaling, multi-replica sampler, erasure coding, cross-region replication, and TODOs.
- All services expose Prometheus metrics at `/metrics`.
- Helm chart and Terraform snippets in `infra/` for k8s/cloud deployment.

---

## Directory Structure
```
titanpipe/
├─ infra/           # Infra: docker-compose, helm, terraform
├─ services/        # Go microservices: ingest, catalog, shardmgr, sampler, edge-cache-agent, monitor
├─ sdk/python/      # Python SDK and CLI
├─ tests/           # Unit and e2e tests
├─ tools/           # Data generator and benchmarking tools
├─ docs/            # Architecture, API, deployment docs
├─ .github/         # CI workflows
├─ Makefile         # Dev commands
└─ README.md        # This file
```

---

## License
Apache 2.0

---

## TODOs & Simplifications
- Sampler is single-process (see `services/sampler/` for scaling TODOs)
- Edge cache uses simple LRFU (see `services/edge-cache-agent/` for production notes)
- Validators are regex-based (see `services/ingest/internal/validators/` for extension)
- No ElasticSearch (Postgres full-text only)
- Benchmarks are synthetic and small-scale

See `docs/` for full details and extension instructions.
