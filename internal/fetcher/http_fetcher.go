package fetcher

import (
	"crypto/tls"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"time"
)

var userAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
	// thêm 5-10 cái nữa
}

type HTTPFetcher struct {
	client *http.Client
}

func NewHTTPFetcher() *HTTPFetcher {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: false},
		MaxConnsPerHost: 10,
	}
	return &HTTPFetcher{
		client: &http.Client{
			Transport: tr,
			Timeout:   10 * time.Second,
			// Follow redirect tự động
		},
	}
}

func (f *HTTPFetcher) Client() *http.Client {
	return f.client
}

func (f *HTTPFetcher) Fetch(rawURL string) (*FetchResult, error) {
	start := time.Now()

	// Validate scheme
	u, err := url.ParseRequestURI(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("invalid or unsupported URL: %s", rawURL)
	}

	req, _ := http.NewRequest("GET", rawURL, nil)
	req.Header.Set("User-Agent", userAgents[rand.Intn(len(userAgents))])

	var resp *http.Response
	for attempt := 0; attempt < 3; attempt++ {
		resp, err = f.client.Do(req)
		if err == nil && resp.StatusCode < 500 {
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
		// Exponential backoff
		time.Sleep(time.Duration(1<<attempt) * 200 * time.Millisecond)
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Treat non-2xx status codes as errors
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP error: status code %d", resp.StatusCode)
	}

	return &FetchResult{
		URL:        rawURL,
		StatusCode: resp.StatusCode,
		Body:       body,
		Duration:   time.Since(start),
	}, nil
}
