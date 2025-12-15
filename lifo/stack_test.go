package stack_test

import (
	lifo "GO/lib/core/utils-lib/lifo"
	"sync"
	"testing"
)

func TestNewStack(t *testing.T) {
	s := lifo.New[int]()
	if s.TotalLen() != 0 {
		t.Errorf("expected new stack to be empty, got length %d", s.TotalLen())
	}
}

func TestPushPop(t *testing.T) {
	s := lifo.New[string]()
	s.Push("a")
	s.Push("b")
	s.Push("c")

	if got, ok := s.Pop(); !ok || got != "c" {
		t.Errorf("expected 'c', got %q (ok=%v)", got, ok)
	}
	if got, ok := s.Pop(); !ok || got != "b" {
		t.Errorf("expected 'b', got %q (ok=%v)", got, ok)
	}
	if got, ok := s.Pop(); !ok || got != "a" {
		t.Errorf("expected 'a', got %q (ok=%v)", got, ok)
	}
	if got, ok := s.Pop(); ok || got != "" {
		t.Errorf("expected zero value and ok=false, got %q (ok=%v)", got, ok)
	}
}

func TestPopEmptyStack(t *testing.T) {
	s := lifo.New[int]()
	got, ok := s.Pop()
	if ok || got != 0 {
		t.Errorf("expected zero value and ok=false, got %d (ok=%v)", got, ok)
	}
}

func TestTotalLen(t *testing.T) {
	s := lifo.New[int]()
	if s.TotalLen() != 0 {
		t.Errorf("expected length 0, got %d", s.TotalLen())
	}
	s.Push(1)
	s.Push(2)
	if s.TotalLen() != 2 {
		t.Errorf("expected length 2, got %d", s.TotalLen())
	}
	s.Pop()
	if s.TotalLen() != 1 {
		t.Errorf("expected length 1, got %d", s.TotalLen())
	}
}

func TestConcurrentPushPop(t *testing.T) {
	s := lifo.New[int]()
	var wg sync.WaitGroup
	numWorkers := 4
	numOps := 1000

	// Concurrent Push
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numOps; j++ {
				s.Push(id*numOps + j)
			}
		}(i)
	}
	wg.Wait()

	if s.TotalLen() != numWorkers*numOps {
		t.Errorf("expected length %d, got %d", numWorkers*numOps, s.TotalLen())
	}

	// Concurrent Pop
	wg = sync.WaitGroup{}
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < numOps; j++ {
				s.Pop()
			}
		}()
	}
	wg.Wait()

	if s.TotalLen() != 0 {
		t.Errorf("expected length 0 after pops, got %d", s.TotalLen())
	}
}
func TestPopReturnsLastElement(t *testing.T) {
	s := lifo.New[int]()
	s.Push(10)
	s.Push(20)
	s.Push(30)

	val, ok := s.Pop()
	if !ok || val != 30 {
		t.Errorf("expected 30, got %d (ok=%v)", val, ok)
	}
	val, ok = s.Pop()
	if !ok || val != 20 {
		t.Errorf("expected 20, got %d (ok=%v)", val, ok)
	}
	val, ok = s.Pop()
	if !ok || val != 10 {
		t.Errorf("expected 10, got %d (ok=%v)", val, ok)
	}
	val, ok = s.Pop()
	if ok || val != 0 {
		t.Errorf("expected zero value and ok=false, got %d (ok=%v)", val, ok)
	}
}

func TestPopEmptyStackReturnsZeroValue(t *testing.T) {
	s := lifo.New[string]()
	val, ok := s.Pop()
	if ok || val != "" {
		t.Errorf("expected zero value and ok=false, got %q (ok=%v)", val, ok)
	}
}

func TestPopShrinksUnderlyingArray(t *testing.T) {
	s := lifo.New[int]()
	// Fill stack to increase capacity
	for i := 0; i < 100; i++ {
		s.Push(i)
	}
	// Pop most elements to trigger shrink
	for i := 0; i < 98; i++ {
		s.Pop()
	}
	// Capacity should shrink, but we can't access it directly.
	// Instead, check that Pop still works and stack is correct.
	val, ok := s.Pop()
	if !ok || val != 1 {
		t.Errorf("expected 1, got %d (ok=%v)", val, ok)
	}
	val, ok = s.Pop()
	if !ok || val != 0 {
		t.Errorf("expected 0, got %d (ok=%v)", val, ok)
	}
	val, ok = s.Pop()
	if ok || val != 0 {
		t.Errorf("expected zero value and ok=false, got %d (ok=%v)", val, ok)
	}
}

func TestPopConcurrentSafety(t *testing.T) {
	s := lifo.New[int]()
	for i := 0; i < 1000; i++ {
		s.Push(i)
	}
	var wg sync.WaitGroup
	results := make(chan int, 1000)
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			val, ok := s.Pop()
			if ok {
				results <- val
			}
		}()
	}
	wg.Wait()
	close(results)
	if s.TotalLen() != 0 {
		t.Errorf("expected stack to be empty, got length %d", s.TotalLen())
	}
	// Check all popped values are unique and in expected range
	seen := make(map[int]bool)
	for val := range results {
		if val < 0 || val >= 1000 {
			t.Errorf("unexpected value popped: %d", val)
		}
		if seen[val] {
			t.Errorf("duplicate value popped: %d", val)
		}
		seen[val] = true
	}
	if len(seen) != 1000 {
		t.Errorf("expected 1000 unique pops, got %d", len(seen))
	}
}
func BenchmarkPushPop(b *testing.B) {
	s := lifo.New[int]()
	for i := 0; i < b.N; i++ {
		s.Push(i)
	}
	for i := 0; i < b.N; i++ {
		s.Pop()
	}
}

func BenchmarkConcurrentPushPop(b *testing.B) {
	s := lifo.New[int]()
	var wg sync.WaitGroup
	numWorkers := 4

	b.ResetTimer()
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < b.N/numWorkers; j++ {
				s.Push(id*b.N/numWorkers + j)
			}
		}(i)
	}
	wg.Wait()

	wg = sync.WaitGroup{}
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < b.N/numWorkers; j++ {
				s.Pop()
			}
		}()
	}
	wg.Wait()
}
