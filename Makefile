# TitanPipe Makefile

.PHONY: dev build test lint clean proto

dev:
	cd infra && docker-compose up --build

build:
	cd services/ingest && go build -o ../../bin/titan-ingest ./cmd/ingest_main.go
	cd services/catalog && go build -o ../../bin/titan-catalog ./cmd/server_main.go
	cd services/shardmgr && go build -o ../../bin/titan-shardmgr ./cmd/main.go
	cd services/sampler && go build -o ../../bin/titan-sampler ./cmd/main.go
	cd services/edge-cache-agent && go build -o ../../bin/titan-edge-cache-agent ./cmd/main.go

	cd sdk/python && pip install -e .

	@echo "Build complete."

test:
	cd services/ingest && go test ./...
	cd services/catalog && go test ./...
	cd services/shardmgr && go test ./...
	cd services/sampler && go test ./...
	cd services/edge-cache-agent && go test ./...
	cd sdk/python && pytest
	cd tests && pytest

lint:
	cd services/ingest && golangci-lint run
	cd services/catalog && golangci-lint run
	cd services/shardmgr && golangci-lint run
	cd services/sampler && golangci-lint run
	cd services/edge-cache-agent && golangci-lint run
	cd sdk/python && flake8 titan

clean:
	rm -rf bin/*
	docker-compose down -v
	cd infra && docker-compose down -v
	cd sdk/python && python setup.py clean

proto:
	cd proto && protoc --go_out=../services/sampler/internal/sampler --go-grpc_out=../services/sampler/internal/sampler sampler.proto
	cd proto && protoc --python_out=../sdk/python/titan --grpc_python_out=../sdk/python/titan sampler.proto
