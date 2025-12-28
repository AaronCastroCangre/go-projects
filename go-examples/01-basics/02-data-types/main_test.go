package main

import "testing"

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -2, -3, -5},
		{"mixed numbers", -2, 5, 3},
		{"zero", 0, 0, 0},
		{"with zero", 5, 0, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Add(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestIsEven(t *testing.T) {
	tests := []struct {
		n        int
		expected bool
	}{
		{0, true},
		{1, false},
		{2, true},
		{-2, true},
		{-3, false},
		{100, true},
		{101, false},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := IsEven(tt.n)
			if result != tt.expected {
				t.Errorf("IsEven(%d) = %t; want %t", tt.n, result, tt.expected)
			}
		})
	}
}

func TestParseInt(t *testing.T) {
	// Valid cases
	validTests := []struct {
		input    string
		expected int
	}{
		{"0", 0},
		{"42", 42},
		{"-42", -42},
		{"12345", 12345},
	}

	for _, tt := range validTests {
		t.Run(tt.input, func(t *testing.T) {
			result, err := ParseInt(tt.input)
			if err != nil {
				t.Errorf("ParseInt(%q) returned unexpected error: %v", tt.input, err)
			}
			if result != tt.expected {
				t.Errorf("ParseInt(%q) = %d; want %d", tt.input, result, tt.expected)
			}
		})
	}

	// Invalid cases
	invalidInputs := []string{"abc", "12.34", "", "12abc"}
	for _, input := range invalidInputs {
		t.Run("invalid_"+input, func(t *testing.T) {
			_, err := ParseInt(input)
			if err == nil {
				t.Errorf("ParseInt(%q) should return error", input)
			}
		})
	}
}

func TestRuneCount(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"", 0},
		{"hello", 5},
		{"Go语言", 4},           // 2 ASCII + 2 Chinese characters
		{"🚀🌍", 2},             // 2 emojis
		{"Hello, 世界!", 10},   // Mixed
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := RuneCount(tt.input)
			if result != tt.expected {
				t.Errorf("RuneCount(%q) = %d; want %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestNumericRanges(t *testing.T) {
	// Verify type ranges
	var i8 int8 = 127
	var u8 uint8 = 255

	if i8 != 127 {
		t.Errorf("int8 max should be 127, got %d", i8)
	}

	if u8 != 255 {
		t.Errorf("uint8 max should be 255, got %d", u8)
	}
}

func TestTypeConversion(t *testing.T) {
	// int to float64
	intVal := 42
	floatVal := float64(intVal)
	if floatVal != 42.0 {
		t.Errorf("float64(42) should be 42.0, got %f", floatVal)
	}

	// float64 to int (truncation)
	f := 3.9
	i := int(f)
	if i != 3 {
		t.Errorf("int(3.9) should be 3, got %d", i)
	}
}
