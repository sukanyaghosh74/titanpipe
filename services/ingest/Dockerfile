FROM golang:1.20-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o titan-ingest ./cmd/ingest_main.go

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/titan-ingest ./titan-ingest
ENTRYPOINT ["./titan-ingest"]
