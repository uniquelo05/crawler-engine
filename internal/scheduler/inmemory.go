package scheduler

import (
    "errors"
    "strings"
    "sync"
)

type InMemoryScheduler struct {
    mu    sync.Mutex
    queue []string
}

func NewInMemoryScheduler() *InMemoryScheduler {
    return &InMemoryScheduler{}
}

func (s *InMemoryScheduler) Enqueue(url string) error {
    if strings.TrimSpace(url) == "" {
        return errors.New("url cannot be empty")
    }
    s.mu.Lock()
    defer s.mu.Unlock()
    s.queue = append(s.queue, url)
    return nil
}

func (s *InMemoryScheduler) Dequeue() (string, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    if len(s.queue) == 0 {
        return "", ErrEmptyQueue
    }
    url := s.queue[0]
    s.queue = s.queue[1:]
    return url, nil
}

func (s *InMemoryScheduler) Length() int {
    s.mu.Lock()
    defer s.mu.Unlock()
    return len(s.queue)
}