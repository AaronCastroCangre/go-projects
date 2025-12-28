package main

import "testing"

func TestFizzBuzz(t *testing.T) {
	tests := []struct {
		n        int
		expected string
	}{
		{1, "1"},
		{2, "2"},
		{3, "Fizz"},
		{5, "Buzz"},
		{6, "Fizz"},
		{10, "Buzz"},
		{15, "FizzBuzz"},
		{30, "FizzBuzz"},
		{7, "7"},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := FizzBuzz(tt.n)
			if result != tt.expected {
				t.Errorf("FizzBuzz(%d) = %q; want %q", tt.n, result, tt.expected)
			}
		})
	}
}

func TestIsPrime(t *testing.T) {
	tests := []struct {
		n        int
		expected bool
	}{
		{0, false},
		{1, false},
		{2, true},
		{3, true},
		{4, false},
		{5, true},
		{17, true},
		{18, false},
		{97, true},
		{100, false},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := IsPrime(tt.n)
			if result != tt.expected {
				t.Errorf("IsPrime(%d) = %t; want %t", tt.n, result, tt.expected)
			}
		})
	}
}

func TestSum(t *testing.T) {
	tests := []struct {
		n        int
		expected int
	}{
		{0, 0},
		{1, 1},
		{5, 15},      // 1+2+3+4+5
		{10, 55},     // 1+2+...+10
		{100, 5050},  // 1+2+...+100
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := Sum(tt.n)
			if result != tt.expected {
				t.Errorf("Sum(%d) = %d; want %d", tt.n, result, tt.expected)
			}
		})
	}
}

func TestCountVowels(t *testing.T) {
	tests := []struct {
		s        string
		expected int
	}{
		{"", 0},
		{"bcdfg", 0},
		{"aeiou", 5},
		{"AEIOU", 5},
		{"Hello World", 3},
		{"Go Programming", 4},
	}

	for _, tt := range tests {
		t.Run(tt.s, func(t *testing.T) {
			result := CountVowels(tt.s)
			if result != tt.expected {
				t.Errorf("CountVowels(%q) = %d; want %d", tt.s, result, tt.expected)
			}
		})
	}
}

func TestGetGrade(t *testing.T) {
	tests := []struct {
		score    int
		expected string
	}{
		{100, "A"},
		{95, "A"},
		{90, "A"},
		{89, "B"},
		{80, "B"},
		{79, "C"},
		{70, "C"},
		{69, "D"},
		{60, "D"},
		{59, "F"},
		{0, "F"},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := GetGrade(tt.score)
			if result != tt.expected {
				t.Errorf("GetGrade(%d) = %q; want %q", tt.score, result, tt.expected)
			}
		})
	}
}

func TestFindIndex(t *testing.T) {
	slice := []int{10, 20, 30, 40, 50}

	tests := []struct {
		target   int
		expected int
	}{
		{10, 0},
		{30, 2},
		{50, 4},
		{100, -1},
		{0, -1},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := FindIndex(slice, tt.target)
			if result != tt.expected {
				t.Errorf("FindIndex(slice, %d) = %d; want %d", tt.target, result, tt.expected)
			}
		})
	}
}

func TestFindIndexEmpty(t *testing.T) {
	empty := []int{}
	result := FindIndex(empty, 5)
	if result != -1 {
		t.Errorf("FindIndex(empty, 5) = %d; want -1", result)
	}
}

// Benchmark for IsPrime
func BenchmarkIsPrime(b *testing.B) {
	for i := 0; i < b.N; i++ {
		IsPrime(104729) // 10000th prime number
	}
}

// Benchmark for FizzBuzz
func BenchmarkFizzBuzz(b *testing.B) {
	for i := 0; i < b.N; i++ {
		for j := 1; j <= 100; j++ {
			FizzBuzz(j)
		}
	}
}
