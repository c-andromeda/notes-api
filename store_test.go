package main

import (
	"sync"
	"testing"
)

func TestConcurrentCreate(t *testing.T) {
	s := NewStore()
	const n = 2000

	var wg sync.WaitGroup

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Create("text")
		}()
	}

	wg.Wait()

	if got := len(s.List()); got != n {
		t.Fatalf("created %d notes, store has %d", n, got)
	}
}
