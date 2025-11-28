package integration_test
import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)
func TestFullPipeline(t *testing.T) {
    // Tạo mock server
    ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte(`<html><head><title>Test Page</title><meta name="description" content="desc"></head><body><h1>Hello</h1><a href="/page2">link</a></body></html>`))
    }))
    defer ts.Close()

    // Temp dir
    tmpDir, _ := os.MkdirTemp("", "crawler-test")
    defer os.RemoveAll(tmpDir)

    // Override main logic hoặc tạo hàm riêng để test
    // (có thể extract pipeline thành hàm riêng để dễ test)
}