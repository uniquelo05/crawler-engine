package scheduler

import "errors"

var ErrEmptyQueue = errors.New("queue is empty")

type Scheduler interface {
    Enqueue(url string) error
    Dequeue() (string, error)
    Length() int
}