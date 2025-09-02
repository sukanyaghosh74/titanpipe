# TitanPipe Deployment Guide

## Helm Chart (Kubernetes)
- See `infra/k8s/helm-chart/` for values and templates.
- Example:
```sh
helm install titanpipe infra/k8s/helm-chart --values infra/k8s/helm-chart/values.yaml
```

## Resource Recommendations
- Ingest: 2 CPU, 4GB RAM per worker
- Catalog: 2 CPU, 4GB RAM
- Sampler: 4 CPU, 8GB RAM (scale out for prod)
- Edge Cache: 2 CPU, 32GB RAM, NVMe SSD
- MinIO: 4 CPU, 16GB RAM, large disk
- Postgres: 2 CPU, 8GB RAM

## AWS/Terraform
- See `infra/terraform/aws_minio_s3.tf` for S3/MinIO provisioning.
- Example snippet:
```hcl
resource "aws_s3_bucket" "titan_data" {
  bucket = "titan-data"
}
```

## K8s Notes
- All services expose Prometheus metrics at `/metrics`.
- Use node affinity for edge cache agents.
- For EKS: use IRSA for S3 access, provision SSDs for edge cache.

---

See `docs/architecture.md` for scaling and production TODOs.
