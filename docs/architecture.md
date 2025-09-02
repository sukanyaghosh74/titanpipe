# TitanPipe Architecture

## Overview
TitanPipe is a modular, scalable data pipeline for petabyte-scale ML training. It enables high-throughput, low-latency, reproducible data ingestion, cataloging, sharding, sampling, and serving, with edge caching and monitoring.

---

## System Components
- **Ingest Workers**: Pull, normalize, validate, chunk, deduplicate, upload, and register data.
- **Chunked Object Store**: S3/MinIO for chunk storage and manifests.
- **Catalog Service**: Metadata, manifest, chunk, and provenance tracking (Postgres).
- **Shard Manager**: Shard assignment and reproducible shuffling for distributed training.
- **Sampler**: High-throughput, low-latency batch/sample serving (gRPC/HTTP).
- **Edge Cache Agent**: Local SSD/NVMe cache for fast sample access.
- **Python SDK**: Trainer integration.
- **Monitoring**: Prometheus metrics, Grafana dashboards.

---

## Data Flow Diagram
```mermaid
graph TD
  A[Ingest Worker] -->|Upload Chunks| B[MinIO/S3]
  A -->|Register Metadata| C[Catalog]
  D[Trainer] -->|Open Dataset| C
  D -->|Get Shard Plan| E[ShardMgr]
  D -->|Stream Batches| F[Sampler]
  F -->|Prefetch/Serve| G[Edge Cache]
  F -->|Fetch Chunks| B
  G -->|Cache Miss| B
```

---

## Ingestion Sequence
```mermaid
sequenceDiagram
  participant Ingest
  participant MinIO
  participant Catalog
  Ingest->>MinIO: Upload chunk(s)
  Ingest->>Catalog: Register chunk metadata
  Ingest->>Catalog: Register manifest
```

## Sample Serving Sequence
```mermaid
sequenceDiagram
  participant Trainer
  participant Sampler
  participant EdgeCache
  participant MinIO
  Trainer->>Sampler: StreamBatch/GetSample
  Sampler->>EdgeCache: Lookup chunk
  EdgeCache-->>Sampler: Hit/Miss
  Sampler->>MinIO: Fetch chunk (if miss)
  Sampler-->>Trainer: Return batch/sample
```

---

## Scaling & Production TODOs
- Sampler: Multi-replica, leader election, consistent hashing
- Edge cache: Distributed cache, erasure coding, cross-region replication
- Catalog: ElasticSearch for advanced search
- Object store: S3 versioning, lifecycle, multi-region
- Monitoring: SLO alerting, distributed tracing

---

See `docs/deployment.md` for deployment and scaling notes.
