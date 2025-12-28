package main

import (
	"reflect"
	"sort"
	"testing"
)

func TestWordFrequency(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		expected map[string]int
	}{
		{
			name: "simple text",
			text: "the cat sat on the mat",
			expected: map[string]int{
				"the": 2,
				"cat": 1,
				"sat": 1,
				"on":  1,
				"mat": 1,
			},
		},
		{
			name:     "empty string",
			text:     "",
			expected: map[string]int{},
		},
		{
			name: "single word",
			text: "hello",
			expected: map[string]int{
				"hello": 1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := WordFrequency(tt.text)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("WordFrequency(%q) = %v; want %v", tt.text, result, tt.expected)
			}
		})
	}
}

func TestGroupBy(t *testing.T) {
	numbers := []int{1, 2, 3, 4, 5, 6}

	result := GroupBy(numbers, func(n int) string {
		if n%2 == 0 {
			return "even"
		}
		return "odd"
	})

	expectedOdd := []int{1, 3, 5}
	expectedEven := []int{2, 4, 6}

	if !reflect.DeepEqual(result["odd"], expectedOdd) {
		t.Errorf("GroupBy odd = %v; want %v", result["odd"], expectedOdd)
	}

	if !reflect.DeepEqual(result["even"], expectedEven) {
		t.Errorf("GroupBy even = %v; want %v", result["even"], expectedEven)
	}
}

func TestInvertMap(t *testing.T) {
	original := map[string]int{"a": 1, "b": 2, "c": 3}
	result := InvertMap(original)

	expected := map[int]string{1: "a", 2: "b", 3: "c"}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("InvertMap = %v; want %v", result, expected)
	}
}

func TestMergeMaps(t *testing.T) {
	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map[string]int{"b": 3, "c": 4}

	result := MergeMaps(map1, map2)

	// b should be overwritten by map2
	expected := map[string]int{"a": 1, "b": 3, "c": 4}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("MergeMaps = %v; want %v", result, expected)
	}
}

func TestMergeMapsEmpty(t *testing.T) {
	result := MergeMaps()
	if len(result) != 0 {
		t.Errorf("MergeMaps() should return empty map, got %v", result)
	}
}

func TestKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	result := Keys(m)

	sort.Strings(result) // Sort for consistent comparison
	expected := []string{"a", "b", "c"}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Keys = %v; want %v", result, expected)
	}
}

func TestKeysEmpty(t *testing.T) {
	m := map[string]int{}
	result := Keys(m)

	if len(result) != 0 {
		t.Errorf("Keys of empty map should be empty, got %v", result)
	}
}

func TestValues(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	result := Values(m)

	sort.Ints(result) // Sort for consistent comparison
	expected := []int{1, 2, 3}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Values = %v; want %v", result, expected)
	}
}

func TestGetOrDefault(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}

	tests := []struct {
		key        string
		defaultVal int
		expected   int
	}{
		{"a", 0, 1},      // exists
		{"b", 0, 2},      // exists
		{"c", 100, 100},  // doesn't exist, use default
		{"d", -1, -1},    // doesn't exist, use default
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			result := GetOrDefault(m, tt.key, tt.defaultVal)
			if result != tt.expected {
				t.Errorf("GetOrDefault(m, %q, %d) = %d; want %d", tt.key, tt.defaultVal, result, tt.expected)
			}
		})
	}
}

func TestMapBasicOperations(t *testing.T) {
	m := make(map[string]int)

	// Test empty map
	if len(m) != 0 {
		t.Errorf("new map should have length 0, got %d", len(m))
	}

	// Test write
	m["key"] = 42
	if m["key"] != 42 {
		t.Errorf("m[\"key\"] should be 42, got %d", m["key"])
	}

	// Test existence
	_, exists := m["key"]
	if !exists {
		t.Error("key should exist")
	}

	_, exists = m["nonexistent"]
	if exists {
		t.Error("nonexistent should not exist")
	}

	// Test delete
	delete(m, "key")
	_, exists = m["key"]
	if exists {
		t.Error("key should not exist after delete")
	}
}

func TestMapZeroValue(t *testing.T) {
	m := make(map[string]int)

	// Reading non-existent key returns zero value
	val := m["nonexistent"]
	if val != 0 {
		t.Errorf("zero value for int should be 0, got %d", val)
	}
}

// Benchmark
func BenchmarkMapWrite(b *testing.B) {
	m := make(map[int]int)
	for i := 0; i < b.N; i++ {
		m[i] = i
	}
}

func BenchmarkMapRead(b *testing.B) {
	m := make(map[int]int, b.N)
	for i := 0; i < b.N; i++ {
		m[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m[i]
	}
}
