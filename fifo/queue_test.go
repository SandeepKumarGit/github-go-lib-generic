package queue_test

import (
	queue "GO/lib/core/utils-lib/fifo"
	"sync"
	"testing"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		want *queue.Queue[string]
	}{
		{
			name: "New queue is empty",
			want: &queue.Queue[string]{Data: []string{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := queue.New[string]()
			if q.TotalLen() != 0 {
				t.Errorf("expected empty queue, got length %d", q.TotalLen())
			}
		})
	}
}

func TestEnqueueDequeue(t *testing.T) {
	q := queue.New[int]()
	q.Enqueue(1)
	q.Enqueue(2)
	q.Enqueue(3)

	if got, ok := q.Dequeue(); !ok || got != 1 {
		t.Errorf("expected 1, got %d (ok=%v)", got, ok)
	}
	if got, ok := q.Dequeue(); !ok || got != 2 {
		t.Errorf("expected 2, got %d (ok=%v)", got, ok)
	}
	if got, ok := q.Dequeue(); !ok || got != 3 {
		t.Errorf("expected 3, got %d (ok=%v)", got, ok)
	}
	if got, ok := q.Dequeue(); ok || got != 0 {
		t.Errorf("expected zero value and ok=false, got %d (ok=%v)", got, ok)
	}
}

func TestDequeueEmptyQueue(t *testing.T) {
	q := queue.New[string]()
	got, ok := q.Dequeue()
	if ok || got != "" {
		t.Errorf("expected empty string and ok=false, got %q (ok=%v)", got, ok)
	}
}

func BenchmarkEnqueueDequeue(b *testing.B) {
	q := queue.New[int]()
	for i := 0; i < b.N; i++ {
		q.Enqueue(i)
	}
	for i := 0; i < b.N; i++ {
		q.Dequeue()
	}
}

func BenchmarkConcurrentEnqueueDequeue(b *testing.B) {
	q := queue.New[int]()

	var wg sync.WaitGroup
	numWorkers := 4 // number of concurrent goroutines

	b.ResetTimer() // start measuring from here
	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < b.N/numWorkers; i++ {
				q.Enqueue(i)
			}
		}()
	}

	for range numWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < b.N/numWorkers; i++ {
				q.Dequeue()
			}
		}()
	}

	wg.Wait()
}
