import subprocess

# Example: run titan-ingest CLI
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
