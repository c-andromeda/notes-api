package main

import (
	"strings"
	"testing"
)

// body is roughly the size of a typical imported note (about 4 KB).
var body = strings.Repeat("meeting notes ", 300)

func BenchmarkCreate(b *testing.B) {
	s := NewStore()
	for i := 0; i < b.N; i++ {
		s.Create(body)
	}
}

func BenchmarkCreateParallel(b *testing.B) {
	s := NewStore()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			s.Create(body)
		}
	})
}
