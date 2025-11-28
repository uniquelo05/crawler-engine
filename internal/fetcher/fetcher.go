package fetcher

import "time"

type FetchResult struct {
    URL        string
    StatusCode int
    Body       []byte
    Duration   time.Duration
}

type Fetcher interface {
    Fetch(url string) (*FetchResult, error)
}