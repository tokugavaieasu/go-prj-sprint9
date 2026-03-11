package main

import (
	"math/rand"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	rand.Seed(12345)

	tests := []struct {
		name string
		size int
	}{
		{"zero size", 0},
		{"size one", 1},
		{"size ten", 10},
		{"size hundred", 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.size {
				t.Errorf("length = %d, want %d", len(got), tt.size)
			}
			for i, v := range got {
				if v <= 0 {
					t.Errorf("element at index %d = %d, want >0", i, v)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"single element", []int{42}, 42},
		{"multiple elements", []int{1, 5, 3, 9, 2}, 9},
		{"all equal", []int{7, 7, 7, 7}, 7},
		{"max at beginning", []int{100, 1, 2, 3}, 100},
		{"max at end", []int{1, 2, 3, 100}, 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	rand.Seed(12345)
	predefinedTests := []struct {
		name string
		data []int
	}{
		{"empty", []int{}},
		{"single element", []int{99}},
		{"few elements (< CHUNKS)", []int{3, 1, 4, 2}},
		{"exactly CHUNKS elements", []int{10, 20, 30, 40, 50, 60, 70, 80}},
		{"more than CHUNKS elements", []int{100, 200, 300, 400, 500, 600, 700, 800, 900, 1000}},
	}
	for _, tt := range predefinedTests {
		t.Run(tt.name, func(t *testing.T) {
			want := maximum(tt.data)
			if got := maxChunks(tt.data); got != want {
				t.Errorf("maxChunks() = %d, maximum() = %d", got, want)
			}
		})
	}

	sizes := []int{0, 1, 2, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 100, 1000}
	for _, size := range sizes {
		t.Run("random size "+string(rune(size)), func(t *testing.T) {
			data := generateRandomElements(size)
			want := maximum(data)
			if got := maxChunks(data); got != want {
				t.Errorf("size %d: maxChunks() = %d, maximum() = %d", size, got, want)
			}
		})
	}
}

func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(1_000_000) 
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		maximum(data)
	}
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(1_000_000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		maxChunks(data)
	}
}
