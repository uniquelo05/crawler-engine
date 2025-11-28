package storage

import (
	"github.com/uniquelo05/crawler-engine/internal/parser"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type LocalStorage struct {
    baseDir string
}

func NewLocalStorage(baseDir string) (*LocalStorage, error) {
    if err := os.MkdirAll(filepath.Join(baseDir, "raw"), 0755); err != nil {
        return nil, err
    }
    if err := os.MkdirAll(filepath.Join(baseDir, "parsed"), 0755); err != nil {
        return nil, err
    }
    return &LocalStorage{baseDir: baseDir}, nil
}

func (s *LocalStorage) SaveRaw(rawURL string, data []byte) error {
    filename := urlToFilename(rawURL) + ".html"
    path := filepath.Join(s.baseDir, "raw", filename)
    return os.WriteFile(path, data, 0644)
}

func (s *LocalStorage) SaveParsed(rawURL string, parsed *parser.ParseResult) error {
    filename := urlToFilename(rawURL) + ".json"
    path := filepath.Join(s.baseDir, "parsed", filename)

    data, err := json.MarshalIndent(parsed, "", "  ")
    if err != nil {
        return err
    }
    return os.WriteFile(path, data, 0644)
}

func urlToFilename(rawURL string) string {
    u, _ := url.Parse(rawURL)
    host := strings.ReplaceAll(u.Host, ":", "_")
    path := strings.Trim(u.Path, "/")
    if path == "" {
        path = "index"
    }
    return fmt.Sprintf("%s_%s", host, path)
}