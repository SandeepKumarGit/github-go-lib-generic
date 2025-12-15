package stack

import "sync"

type IStack[T any] interface {
	Push(item T)
	Pop() (T, bool)
	TotalLen() int
}
type Stack[T any] struct {
	Data []T
	mu   *sync.RWMutex
}

func New[T any]() IStack[T] {
	return &Stack[T]{
		Data: make([]T, 0),
		mu:   &sync.RWMutex{},
	}
}

// Push adds an item of type T to the end of the Stack.
// This method is thread-safe and can be called concurrently.
func (q *Stack[T]) Push(item T) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.Data = append(q.Data, item)
}

// Pop removes and returns the last element from the Stack.
// If the Stack is empty, it returns the zero value of type T.
func (q *Stack[T]) Pop() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.Data) == 0 {
		var zero T
		return zero, false
	}
	getData := q.Data[len(q.Data)-1]
	q.Data = q.Data[:len(q.Data)-1]

	// shrink underlying array if too empty
	// use only 25% of capacity
	if len(q.Data)*4 < cap(q.Data) {
		newData := make([]T, len(q.Data))
		copy(newData, q.Data)
		q.Data = newData
	}
	return getData, true
}

// TotalLen returns the total number of elements in the Stack.
func (q *Stack[T]) TotalLen() int {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return len(q.Data)
}
