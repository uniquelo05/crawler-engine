package scheduler_test

import (
	"github.com/uniquelo05/crawler-engine/internal/scheduler"
	"testing"
)

func TestEnqueueDequeue(t *testing.T) {
	s := scheduler.NewInMemoryScheduler()

	err := s.Enqueue("https://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	url, err := s.Dequeue()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if url != "https://example.com" {
		t.Errorf("expected 'https://example.com', got '%s'", url)
	}
}

func TestDequeueEmptyQueue(t *testing.T) {
	s := scheduler.NewInMemoryScheduler()

	_, err := s.Dequeue()
	if err != scheduler.ErrEmptyQueue {
		t.Errorf("expected ErrEmptyQueue, got %v", err)
	}
}

func TestFIFOOrder(t *testing.T) {
	s := scheduler.NewInMemoryScheduler()

	s.Enqueue("https://example1.com")
	s.Enqueue("https://example2.com")

	url1, _ := s.Dequeue()
	url2, _ := s.Dequeue()

	if url1 != "https://example1.com" {
		t.Errorf("expected 'https://example1.com', got '%s'", url1)
	}

	if url2 != "https://example2.com" {
		t.Errorf("expected 'https://example2.com', got '%s'", url2)
	}
}

func TestLength(t *testing.T) {
	s := scheduler.NewInMemoryScheduler()

	s.Enqueue("https://example.com")
	if s.Length() != 1 {
		t.Errorf("expected length 1, got %d", s.Length())
	}

	s.Dequeue()
	if s.Length() != 0 {
		t.Errorf("expected length 0, got %d", s.Length())
	}
}
