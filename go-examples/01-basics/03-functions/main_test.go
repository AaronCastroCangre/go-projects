package main

import (
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		a, b     int
		expected int
	}{
		{1, 2, 3},
		{0, 0, 0},
		{-1, 1, 0},
		{-5, -3, -8},
	}

	for _, tt := range tests {
		result := add(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("add(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
		}
	}
}

func TestCalculate(t *testing.T) {
	sum, product := calculate(4, 5)

	if sum != 9 {
		t.Errorf("calculate(4, 5) sum = %d; want 9", sum)
	}

	if product != 20 {
		t.Errorf("calculate(4, 5) product = %d; want 20", product)
	}
}

func TestDivide(t *testing.T) {
	quotient, remainder := divide(17, 5)

	if quotient != 3 {
		t.Errorf("divide(17, 5) quotient = %d; want 3", quotient)
	}

	if remainder != 2 {
		t.Errorf("divide(17, 5) remainder = %d; want 2", remainder)
	}
}

func TestSafeDivide(t *testing.T) {
	// Valid division
	result, err := safeDivide(10, 2)
	if err != nil {
		t.Errorf("safeDivide(10, 2) returned unexpected error: %v", err)
	}
	if result != 5 {
		t.Errorf("safeDivide(10, 2) = %d; want 5", result)
	}

	// Division by zero
	_, err = safeDivide(10, 0)
	if err == nil {
		t.Error("safeDivide(10, 0) should return error")
	}
}

func TestSumAll(t *testing.T) {
	tests := []struct {
		name     string
		numbers  []int
		expected int
	}{
		{"empty", []int{}, 0},
		{"single", []int{5}, 5},
		{"multiple", []int{1, 2, 3, 4, 5}, 15},
		{"with negatives", []int{-1, 2, -3, 4}, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sumAll(tt.numbers...)
			if result != tt.expected {
				t.Errorf("sumAll(%v) = %d; want %d", tt.numbers, result, tt.expected)
			}
		})
	}
}

func TestMultiplier(t *testing.T) {
	double := multiplier(2)
	triple := multiplier(3)

	if result := double(5); result != 10 {
		t.Errorf("double(5) = %d; want 10", result)
	}

	if result := triple(5); result != 15 {
		t.Errorf("triple(5) = %d; want 15", result)
	}
}

func TestCreateCounter(t *testing.T) {
	counter := createCounter()

	if result := counter(); result != 1 {
		t.Errorf("counter() first call = %d; want 1", result)
	}

	if result := counter(); result != 2 {
		t.Errorf("counter() second call = %d; want 2", result)
	}

	if result := counter(); result != 3 {
		t.Errorf("counter() third call = %d; want 3", result)
	}
}

func TestMapInts(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}

	squared := mapInts(nums, func(n int) int { return n * n })
	expected := []int{1, 4, 9, 16, 25}

	if len(squared) != len(expected) {
		t.Fatalf("mapInts length = %d; want %d", len(squared), len(expected))
	}

	for i, v := range squared {
		if v != expected[i] {
			t.Errorf("squared[%d] = %d; want %d", i, v, expected[i])
		}
	}
}

func TestFilterInts(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5, 6}

	evens := filterInts(nums, func(n int) bool { return n%2 == 0 })
	expected := []int{2, 4, 6}

	if len(evens) != len(expected) {
		t.Fatalf("filterInts length = %d; want %d", len(evens), len(expected))
	}

	for i, v := range evens {
		if v != expected[i] {
			t.Errorf("evens[%d] = %d; want %d", i, v, expected[i])
		}
	}
}

func TestReduceInts(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}

	sum := reduceInts(nums, 0, func(acc, n int) int { return acc + n })
	if sum != 15 {
		t.Errorf("reduce sum = %d; want 15", sum)
	}

	product := reduceInts(nums, 1, func(acc, n int) int { return acc * n })
	if product != 120 {
		t.Errorf("reduce product = %d; want 120", product)
	}
}

func TestFactorial(t *testing.T) {
	tests := []struct {
		n        int
		expected int
	}{
		{0, 1},
		{1, 1},
		{5, 120},
		{10, 3628800},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := factorial(tt.n)
			if result != tt.expected {
				t.Errorf("factorial(%d) = %d; want %d", tt.n, result, tt.expected)
			}
		})
	}
}

func TestFibonacci(t *testing.T) {
	tests := []struct {
		n        int
		expected int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{10, 55},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := fibonacci(tt.n)
			if result != tt.expected {
				t.Errorf("fibonacci(%d) = %d; want %d", tt.n, result, tt.expected)
			}
		})
	}
}

func TestRectangle(t *testing.T) {
	rect := Rectangle{Width: 10, Height: 5}

	if area := rect.Area(); area != 50 {
		t.Errorf("Area() = %d; want 50", area)
	}

	if perimeter := rect.Perimeter(); perimeter != 30 {
		t.Errorf("Perimeter() = %d; want 30", perimeter)
	}

	rect.Scale(2)
	if rect.Width != 20 || rect.Height != 10 {
		t.Errorf("After Scale(2): Width=%d, Height=%d; want 20, 10", rect.Width, rect.Height)
	}
}

func TestJoinStrings(t *testing.T) {
	result := JoinStrings(", ", "a", "b", "c")
	expected := "a, b, c"

	if result != expected {
		t.Errorf("JoinStrings = %q; want %q", result, expected)
	}
}

// Benchmark for factorial
func BenchmarkFactorial(b *testing.B) {
	for i := 0; i < b.N; i++ {
		factorial(20)
	}
}
