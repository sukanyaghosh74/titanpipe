FROM golang:1.20-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o titan-edge-cache-agent ./cmd/main.go

FROM alpine:3.18
WORKDIR /app
COPY --from=builder /app/titan-edge-cache-agent ./titan-edge-cache-agent
ENTRYPOINT ["./titan-edge-cache-agent"]
