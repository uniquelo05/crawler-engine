High-performance crawler engine written in Golang.

## Structure
- cmd/crawler-engine: entrypoint
- internal/: private packages (scheduler, fetcher, parser, storage)
- configs/: config files

## Run
```bash
go run cmd/crawler-engine/main.go

## Docker container
```bash
# Trong thư mục crawler-engine
docker build -t crawler-engine:local .
docker run --rm crawler-engine:local --help
docker run --rm -v "$(pwd)/data:/data" crawler-engine:local crawl --url=https://example.com
# Image size thường chỉ 8–15MB