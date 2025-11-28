package fetcher_test

import (
	"github.com/uniquelo05/crawler-engine/internal/fetcher"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPFetcher_Success(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	}
	ts := httptest.NewServer(http.HandlerFunc(handler))
	defer ts.Close()

	f := fetcher.NewHTTPFetcher()
	result, err := f.Fetch(ts.URL)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if string(result.Body) != "Hello, World!" {
		t.Errorf("expected 'Hello, World!', got '%s'", string(result.Body))
	}
}

func TestHTTPFetcher_ServerError(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}
	ts := httptest.NewServer(http.HandlerFunc(handler))
	defer ts.Close()

	f := fetcher.NewHTTPFetcher()
	_, err := f.Fetch(ts.URL)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestHTTPFetcher_Timeout(t *testing.T) {
	handler := func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}
	ts := httptest.NewServer(http.HandlerFunc(handler))
	defer ts.Close()

	f := fetcher.NewHTTPFetcher()
	f.Client().Timeout = 1 * time.Second

	_, err := f.Fetch(ts.URL)

	if err == nil {
		t.Fatal("expected a timeout error, got nil")
	}
}
