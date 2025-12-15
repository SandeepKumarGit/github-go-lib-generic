package queue

import "sync"

type IQueue[T any] interface {
	Enqueue(item T)
	Dequeue() (T, bool)
	TotalLen() int
}
type Queue[T any] struct {
	Data []T
	mu   *sync.RWMutex
}

func New[T any]() IQueue[T] {
	return &Queue[T]{
		Data: make([]T, 0),
		mu:   &sync.RWMutex{},
	}
}

// Enqueue adds an item of type T to the end of the queue.
// This method is thread-safe and can be called concurrently.
func (q *Queue[T]) Enqueue(item T) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.Data = append(q.Data, item)
}

// Dequeue removes and returns the front element from the queue.
// If the queue is empty, it returns the zero value of type T.
func (q *Queue[T]) Dequeue() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.Data) == 0 {
		var zero T
		return zero, false
	}
	getData := q.Data[0]
	tempData := q.Data[1:]

	// shrink underlying array if too empty
	// use only 25% of capacity
	if len(q.Data)*4 < cap(q.Data) {
		newData := make([]T, len(tempData))
		copy(newData, tempData)
		q.Data = newData
	}
	return getData, true
}

// TotalLen returns the total number of elements in the queue.
func (q *Queue[T]) TotalLen() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.Data)
}
