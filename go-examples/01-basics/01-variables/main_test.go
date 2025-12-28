package main

import "testing"

func TestDemonstrateVariables(t *testing.T) {
	name, count, active := DemonstrateVariables()

	if name != "example" {
		t.Errorf("expected name to be 'example', got %s", name)
	}

	if count != 10 {
		t.Errorf("expected count to be 10, got %d", count)
	}

	if !active {
		t.Error("expected active to be true")
	}
}

func TestGetValueAndError(t *testing.T) {
	value, err := GetValueAndError()

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	if value != 42 {
		t.Errorf("expected value to be 42, got %d", value)
	}
}

func TestConstants(t *testing.T) {
	// Test that constants have expected values
	if Pi != 3.14159 {
		t.Errorf("expected Pi to be 3.14159, got %f", Pi)
	}

	if MaxUsers != 100 {
		t.Errorf("expected MaxUsers to be 100, got %d", MaxUsers)
	}

	if AppName != "GoExamples" {
		t.Errorf("expected AppName to be 'GoExamples', got %s", AppName)
	}
}

func TestIotaConstants(t *testing.T) {
	// Test iota-generated constants
	tests := []struct {
		name     string
		day      int
		expected int
	}{
		{"Sunday", Sunday, 0},
		{"Monday", Monday, 1},
		{"Tuesday", Tuesday, 2},
		{"Wednesday", Wednesday, 3},
		{"Thursday", Thursday, 4},
		{"Friday", Friday, 5},
		{"Saturday", Saturday, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.day != tt.expected {
				t.Errorf("expected %s to be %d, got %d", tt.name, tt.expected, tt.day)
			}
		})
	}
}

func TestZeroValues(t *testing.T) {
	var i int
	var f float64
	var s string
	var b bool
	var p *int

	if i != 0 {
		t.Errorf("zero value for int should be 0, got %d", i)
	}

	if f != 0.0 {
		t.Errorf("zero value for float64 should be 0.0, got %f", f)
	}

	if s != "" {
		t.Errorf("zero value for string should be empty, got %q", s)
	}

	if b != false {
		t.Error("zero value for bool should be false")
	}

	if p != nil {
		t.Error("zero value for pointer should be nil")
	}
}
