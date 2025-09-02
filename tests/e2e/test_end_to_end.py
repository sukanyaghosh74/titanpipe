import subprocess
import time
import requests

def test_e2e_pipeline():
    # Start Docker Compose
    subprocess.run(["docker-compose", "-f", "../infra/docker-compose.yaml", "up", "-d", "--build"])
    time.sleep(30)  # Wait for services

    # Generate synthetic data
    subprocess.run(["python", "../../tools/data-gen/generate.py", "--output", "/tmp/synth_data", "--num", "1000", "--type", "images"])

    # Ingest data
    subprocess.run([
        "../bin/titan-ingest",
        "--source", "/tmp/synth_data",
        "--dataset", "mydataset",
        "--version", "2025-09-01",
        "--s3-endpoint", "http://minio:9000",
        "--bucket", "titan-data",
        "--catalog", "http://catalog:8080",
        "--concurrency", "4",
        "--chunk-size", "128MB",
        "--validators", "default"
    ])

    # Validate manifest exists
    resp = requests.get("http://localhost:8080/api/v1/datasets/mydataset/versions/2025-09-01")
    assert resp.ok
    manifest = resp.json()
    assert 'id' in manifest

    # Stream a batch from sampler
    # TODO: Use gRPC or HTTP to fetch a batch from sampler
    # For now, just check sampler is up
    resp = requests.get("http://localhost:9090/metrics")
    assert resp.ok

    # TODO: Validate throughput >= 100 MB/s (stub)
    print("E2E pipeline test passed.")
