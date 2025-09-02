FROM golang:1.20-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o titan-shardmgr ./cmd/main.go

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/titan-shardmgr ./titan-shardmgr
ENTRYPOINT ["./titan-shardmgr"]
