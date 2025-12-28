package main

import (
	"reflect"
	"testing"
)

func TestFilter(t *testing.T) {
	tests := []struct {
		name      string
		input     []int
		predicate func(int) bool
		expected  []int
	}{
		{
			name:      "filter evens",
			input:     []int{1, 2, 3, 4, 5, 6},
			predicate: func(n int) bool { return n%2 == 0 },
			expected:  []int{2, 4, 6},
		},
		{
			name:      "filter positive",
			input:     []int{-2, -1, 0, 1, 2},
			predicate: func(n int) bool { return n > 0 },
			expected:  []int{1, 2},
		},
		{
			name:      "empty slice",
			input:     []int{},
			predicate: func(n int) bool { return true },
			expected:  []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Filter(tt.input, tt.predicate)
			if !reflect.DeepEqual(result, tt.expected) && len(result) != 0 {
				t.Errorf("Filter() = %v; want %v", result, tt.expected)
			}
		})
	}
}

func TestRemoveAt(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		index    int
		expected []int
	}{
		{
			name:     "remove middle",
			input:    []int{1, 2, 3, 4, 5},
			index:    2,
			expected: []int{1, 2, 4, 5},
		},
		{
			name:     "remove first",
			input:    []int{1, 2, 3},
			index:    0,
			expected: []int{2, 3},
		},
		{
			name:     "remove last",
			input:    []int{1, 2, 3},
			index:    2,
			expected: []int{1, 2},
		},
		{
			name:     "invalid index negative",
			input:    []int{1, 2, 3},
			index:    -1,
			expected: []int{1, 2, 3},
		},
		{
			name:     "invalid index too large",
			input:    []int{1, 2, 3},
			index:    10,
			expected: []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Make a copy to avoid modifying test data
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			result := RemoveAt(input, tt.index)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("RemoveAt(%v, %d) = %v; want %v", tt.input, tt.index, result, tt.expected)
			}
		})
	}
}

func TestInsertAt(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		index    int
		value    int
		expected []int
	}{
		{
			name:     "insert middle",
			input:    []int{1, 2, 4, 5},
			index:    2,
			value:    3,
			expected: []int{1, 2, 3, 4, 5},
		},
		{
			name:     "insert first",
			input:    []int{2, 3, 4},
			index:    0,
			value:    1,
			expected: []int{1, 2, 3, 4},
		},
		{
			name:     "insert last",
			input:    []int{1, 2, 3},
			index:    3,
			value:    4,
			expected: []int{1, 2, 3, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := InsertAt(tt.input, tt.index, tt.value)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("InsertAt(%v, %d, %d) = %v; want %v", tt.input, tt.index, tt.value, result, tt.expected)
			}
		})
	}
}

func TestReverse(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "odd length",
			input:    []int{1, 2, 3, 4, 5},
			expected: []int{5, 4, 3, 2, 1},
		},
		{
			name:     "even length",
			input:    []int{1, 2, 3, 4},
			expected: []int{4, 3, 2, 1},
		},
		{
			name:     "single element",
			input:    []int{1},
			expected: []int{1},
		},
		{
			name:     "empty slice",
			input:    []int{},
			expected: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			Reverse(input)
			if !reflect.DeepEqual(input, tt.expected) {
				t.Errorf("Reverse(%v) = %v; want %v", tt.input, input, tt.expected)
			}
		})
	}
}

func TestContains(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}

	tests := []struct {
		value    int
		expected bool
	}{
		{1, true},
		{3, true},
		{5, true},
		{0, false},
		{6, false},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := Contains(slice, tt.value)
			if result != tt.expected {
				t.Errorf("Contains(slice, %d) = %t; want %t", tt.value, result, tt.expected)
			}
		})
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		input    []int
		expected int
	}{
		{[]int{1, 2, 3, 4, 5}, 15},
		{[]int{}, 0},
		{[]int{10}, 10},
		{[]int{-1, 1}, 0},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := Sum(tt.input)
			if result != tt.expected {
				t.Errorf("Sum(%v) = %d; want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestMax(t *testing.T) {
	tests := []struct {
		input    []int
		expected int
		ok       bool
	}{
		{[]int{1, 5, 3, 9, 2}, 9, true},
		{[]int{-5, -1, -10}, -1, true},
		{[]int{42}, 42, true},
		{[]int{}, 0, false},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result, ok := Max(tt.input)
			if ok != tt.ok {
				t.Errorf("Max(%v) ok = %t; want %t", tt.input, ok, tt.ok)
			}
			if ok && result != tt.expected {
				t.Errorf("Max(%v) = %d; want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestUnique(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "with duplicates",
			input:    []int{1, 2, 2, 3, 3, 3, 4},
			expected: []int{1, 2, 3, 4},
		},
		{
			name:     "no duplicates",
			input:    []int{1, 2, 3, 4},
			expected: []int{1, 2, 3, 4},
		},
		{
			name:     "empty slice",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "all same",
			input:    []int{5, 5, 5, 5},
			expected: []int{5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Unique(tt.input)
			if len(result) == 0 && len(tt.expected) == 0 {
				return // Both empty, OK
			}
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Unique(%v) = %v; want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// Benchmark
func BenchmarkReverse(b *testing.B) {
	slice := make([]int, 1000)
	for i := 0; i < 1000; i++ {
		slice[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Reverse(slice)
	}
}

func BenchmarkContains(b *testing.B) {
	slice := make([]int, 1000)
	for i := 0; i < 1000; i++ {
		slice[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Contains(slice, 999)
	}
}
