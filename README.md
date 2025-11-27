High-performance crawler engine written in Golang.

## Structure
- cmd/crawler-engine: entrypoint
- internal/: private packages (scheduler, fetcher, parser, storage)
- configs/: config files

## Run
```bash
go run cmd/crawler-engine/main.go