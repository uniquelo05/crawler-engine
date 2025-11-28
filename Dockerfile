# syntax=docker/dockerfile:1.7
FROM golang:1.25.4-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -extldflags '-static'" \
    -o /crawler ./cmd/crawler-engine/main.go

# Runtime siêu nhẹ
FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /crawler /crawler

# Nếu bạn có file config mẫu muốn copy vào image
# COPY configs/config.yaml.example /configs/config.yaml

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/crawler", "--healthcheck"] || exit 1

ENTRYPOINT ["/crawler"]