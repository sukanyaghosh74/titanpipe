# Getting Started with TitanPipe

## Prerequisites
- Docker & Docker Compose
- Python 3.8+
- Go 1.20+

---

## 1. Clone the Repo
```sh
git clone <repo-url> titanpipe
cd titanpipe
```

## 2. Start the Dev Stack
```sh
make dev
# or
cd infra && docker-compose up --build
```

## 3. Generate Synthetic Data
```sh
python tools/data-gen/generate.py --output /tmp/synth_data --num 10000 --type images
```

## 4. Ingest Data
```sh
./bin/titan-ingest --source /tmp/synth_data --dataset mydataset --version 2025-09-01 --s3-endpoint http://minio:9000 --bucket titan-data --catalog http://catalog:8080 --concurrency 4 --chunk-size 128MB --validators default
```

## 5. Train Example
```sh
cd sdk/python
pip install -e .
python examples/train_example.py --dataset mydataset --version 2025-09-01
```

---

## 6. Run End-to-End Test
```sh
pytest tests/e2e/test_end_to_end.py
```

---

See `docs/architecture.md` for system details and `docs/api_reference.md` for API usage.
