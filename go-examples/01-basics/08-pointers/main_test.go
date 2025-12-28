package main

import (
	"testing"
)

func TestIncrementByPointer(t *testing.T) {
	num := 10
	incrementByPointer(&num)

	if num != 11 {
		t.Errorf("After incrementByPointer: got %d, want 11", num)
	}
}

func TestIncrementByValue(t *testing.T) {
	num := 10
	incrementByValue(num)

	if num != 10 {
		t.Errorf("After incrementByValue: got %d, want 10 (unchanged)", num)
	}
}

func TestCreateNumber(t *testing.T) {
	ptr := createNumber(42)

	if ptr == nil {
		t.Fatal("createNumber returned nil")
	}

	if *ptr != 42 {
		t.Errorf("*ptr = %d; want 42", *ptr)
	}
}

func TestCounter(t *testing.T) {
	c := Counter{}

	// Initial value
	if c.Value() != 0 {
		t.Errorf("Initial value = %d; want 0", c.Value())
	}

	// Increment
	c.Increment()
	if c.Value() != 1 {
		t.Errorf("After Increment: value = %d; want 1", c.Value())
	}

	// Add
	c.Add(10)
	if c.Value() != 11 {
		t.Errorf("After Add(10): value = %d; want 11", c.Value())
	}

	// Reset
	c.Reset()
	if c.Value() != 0 {
		t.Errorf("After Reset: value = %d; want 0", c.Value())
	}
}

func TestSafeDereference(t *testing.T) {
	tests := []struct {
		name       string
		ptr        *int
		defaultVal int
		expected   int
	}{
		{
			name:       "nil pointer",
			ptr:        nil,
			defaultVal: 42,
			expected:   42,
		},
		{
			name:       "valid pointer",
			ptr:        intPtr(100),
			defaultVal: 42,
			expected:   100,
		},
		{
			name:       "zero value pointer",
			ptr:        intPtr(0),
			defaultVal: 42,
			expected:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SafeDereference(tt.ptr, tt.defaultVal)
			if result != tt.expected {
				t.Errorf("SafeDereference = %d; want %d", result, tt.expected)
			}
		})
	}
}

func TestSwap(t *testing.T) {
	tests := []struct {
		a, b           int
		expectedA, expectedB int
	}{
		{1, 2, 2, 1},
		{0, 0, 0, 0},
		{-5, 10, 10, -5},
	}

	for _, tt := range tests {
		a, b := tt.a, tt.b
		Swap(&a, &b)

		if a != tt.expectedA || b != tt.expectedB {
			t.Errorf("Swap(%d, %d) = (%d, %d); want (%d, %d)",
				tt.a, tt.b, a, b, tt.expectedA, tt.expectedB)
		}
	}
}

func TestModifySlice(t *testing.T) {
	slice := []int{1, 2, 3}
	modifySlice(slice)

	if slice[0] != 999 {
		t.Errorf("After modifySlice: slice[0] = %d; want 999", slice[0])
	}
}

func TestAppendToSlice(t *testing.T) {
	slice := []int{1, 2, 3}
	appendToSlice(&slice, 4, 5)

	expected := []int{1, 2, 3, 4, 5}
	if len(slice) != len(expected) {
		t.Fatalf("After appendToSlice: len = %d; want %d", len(slice), len(expected))
	}

	for i, v := range expected {
		if slice[i] != v {
			t.Errorf("slice[%d] = %d; want %d", i, slice[i], v)
		}
	}
}

func TestModifyMap(t *testing.T) {
	m := map[string]int{"a": 1}
	modifyMap(m)

	if m["b"] != 2 {
		t.Errorf("After modifyMap: m[\"b\"] = %d; want 2", m["b"])
	}
}

func TestListLength(t *testing.T) {
	tests := []struct {
		name     string
		list     *Node
		expected int
	}{
		{
			name:     "nil list",
			list:     nil,
			expected: 0,
		},
		{
			name:     "single node",
			list:     &Node{Value: 1},
			expected: 1,
		},
		{
			name:     "three nodes",
			list:     &Node{Value: 1, Next: &Node{Value: 2, Next: &Node{Value: 3}}},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ListLength(tt.list)
			if result != tt.expected {
				t.Errorf("ListLength = %d; want %d", result, tt.expected)
			}
		})
	}
}

func TestFindInList(t *testing.T) {
	list := &Node{Value: 1, Next: &Node{Value: 2, Next: &Node{Value: 3}}}

	// Find existing value
	node := FindInList(list, 2)
	if node == nil {
		t.Fatal("FindInList(2) returned nil")
	}
	if node.Value != 2 {
		t.Errorf("FindInList(2).Value = %d; want 2", node.Value)
	}

	// Find non-existing value
	node = FindInList(list, 100)
	if node != nil {
		t.Errorf("FindInList(100) should return nil, got %+v", node)
	}

	// Find in nil list
	node = FindInList(nil, 1)
	if node != nil {
		t.Error("FindInList on nil list should return nil")
	}
}

func TestNilPointer(t *testing.T) {
	var ptr *int

	if ptr != nil {
		t.Error("Uninitialized pointer should be nil")
	}
}

func TestNewPointer(t *testing.T) {
	ptr := new(int)

	if ptr == nil {
		t.Fatal("new(int) returned nil")
	}

	if *ptr != 0 {
		t.Errorf("*new(int) = %d; want 0 (zero value)", *ptr)
	}
}

func TestPointerToPointer(t *testing.T) {
	a := 10
	ptrA := &a
	ptrPtrA := &ptrA

	**ptrPtrA = 20

	if a != 20 {
		t.Errorf("After **ptrPtrA = 20: a = %d; want 20", a)
	}
}

// Helper function
func intPtr(n int) *int {
	return &n
}

// Benchmark
func BenchmarkPointerReceiver(b *testing.B) {
	c := &Counter{}
	for i := 0; i < b.N; i++ {
		c.Increment()
	}
}

func BenchmarkValueReceiver(b *testing.B) {
	c := Counter{value: 1000}
	for i := 0; i < b.N; i++ {
		c.Value()
	}
}
