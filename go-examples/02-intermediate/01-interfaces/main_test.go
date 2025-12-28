package main

import (
	"math"
	"sort"
	"testing"
)

func TestCircleArea(t *testing.T) {
	c := Circle{Radius: 5}
	expected := math.Pi * 25

	if c.Area() != expected {
		t.Errorf("Circle.Area() = %f; want %f", c.Area(), expected)
	}
}

func TestCirclePerimeter(t *testing.T) {
	c := Circle{Radius: 5}
	expected := 2 * math.Pi * 5

	if c.Perimeter() != expected {
		t.Errorf("Circle.Perimeter() = %f; want %f", c.Perimeter(), expected)
	}
}

func TestRectangleArea(t *testing.T) {
	r := Rectangle{Width: 4, Height: 3}

	if r.Area() != 12 {
		t.Errorf("Rectangle.Area() = %f; want 12", r.Area())
	}
}

func TestRectanglePerimeter(t *testing.T) {
	r := Rectangle{Width: 4, Height: 3}

	if r.Perimeter() != 14 {
		t.Errorf("Rectangle.Perimeter() = %f; want 14", r.Perimeter())
	}
}

func TestTriangleArea(t *testing.T) {
	tri := Triangle{A: 3, B: 4, C: 5}
	expected := 6.0 // 3-4-5 right triangle has area 6

	if math.Abs(tri.Area()-expected) > 0.0001 {
		t.Errorf("Triangle.Area() = %f; want %f", tri.Area(), expected)
	}
}

func TestShapeInterface(t *testing.T) {
	shapes := []Shape{
		Circle{Radius: 1},
		Rectangle{Width: 2, Height: 2},
		Triangle{A: 3, B: 4, C: 5},
	}

	for _, shape := range shapes {
		// Just verify interface is satisfied
		area := shape.Area()
		perimeter := shape.Perimeter()

		if area < 0 {
			t.Errorf("Shape area should be non-negative, got %f", area)
		}

		if perimeter < 0 {
			t.Errorf("Shape perimeter should be non-negative, got %f", perimeter)
		}
	}
}

func TestTotalArea(t *testing.T) {
	shapes := []Shape{
		Rectangle{Width: 2, Height: 3},  // Area = 6
		Rectangle{Width: 4, Height: 5},  // Area = 20
	}

	total := TotalArea(shapes)
	expected := 26.0

	if total != expected {
		t.Errorf("TotalArea = %f; want %f", total, expected)
	}
}

func TestTotalAreaEmpty(t *testing.T) {
	shapes := []Shape{}
	total := TotalArea(shapes)

	if total != 0 {
		t.Errorf("TotalArea of empty slice = %f; want 0", total)
	}
}

func TestLargestShape(t *testing.T) {
	shapes := []Shape{
		Rectangle{Width: 2, Height: 3},  // Area = 6
		Rectangle{Width: 4, Height: 5},  // Area = 20
		Rectangle{Width: 3, Height: 3},  // Area = 9
	}

	largest := LargestShape(shapes)
	expected := 20.0

	if largest.Area() != expected {
		t.Errorf("LargestShape area = %f; want %f", largest.Area(), expected)
	}
}

func TestLargestShapeEmpty(t *testing.T) {
	shapes := []Shape{}
	largest := LargestShape(shapes)

	if largest != nil {
		t.Error("LargestShape of empty slice should be nil")
	}
}

func TestIsShape(t *testing.T) {
	tests := []struct {
		value    interface{}
		expected bool
	}{
		{Circle{Radius: 1}, true},
		{Rectangle{Width: 1, Height: 1}, true},
		{"not a shape", false},
		{42, false},
	}

	for _, tt := range tests {
		result := IsShape(tt.value)
		if result != tt.expected {
			t.Errorf("IsShape(%T) = %t; want %t", tt.value, result, tt.expected)
		}
	}
}

func TestDescribeValue(t *testing.T) {
	tests := []struct {
		value    interface{}
		contains string
	}{
		{42, "Integer"},
		{3.14, "Float64"},
		{true, "Boolean"},
		{"hello", "String"},
		{[]int{1, 2, 3}, "Int slice"},
		{Circle{Radius: 5}, "Shape"},
	}

	for _, tt := range tests {
		result := DescribeValue(tt.value)
		if !containsSubstring(result, tt.contains) {
			t.Errorf("DescribeValue(%v) = %q; should contain %q", tt.value, result, tt.contains)
		}
	}
}

func TestContainer(t *testing.T) {
	c := &Container{}

	// Set string
	c.Set("hello")
	if c.Get() != "hello" {
		t.Errorf("Container.Get() = %v; want hello", c.Get())
	}

	// Set int
	c.Set(42)
	if c.Get() != 42 {
		t.Errorf("Container.Get() = %v; want 42", c.Get())
	}
}

func TestPersonStringer(t *testing.T) {
	p := Person{Name: "Alice", Age: 30}
	result := p.String()

	if !containsSubstring(result, "Alice") {
		t.Errorf("Person.String() should contain name")
	}

	if !containsSubstring(result, "30") {
		t.Errorf("Person.String() should contain age")
	}
}

func TestMyError(t *testing.T) {
	err := MyError{Code: 404, Message: "Not Found"}
	result := err.Error()

	if !containsSubstring(result, "404") {
		t.Error("Error should contain code")
	}

	if !containsSubstring(result, "Not Found") {
		t.Error("Error should contain message")
	}
}

func TestColoredCircle(t *testing.T) {
	cc := ColoredCircle{
		Circle: Circle{Radius: 5},
		color:  "red",
	}

	// Test ColoredShape interface
	var cs ColoredShape = cc
	_ = cs.Area()
	_ = cs.Color()

	if cc.Color() != "red" {
		t.Errorf("Color() = %q; want red", cc.Color())
	}
}

func TestNotifier(t *testing.T) {
	notifiers := []Notifier{
		EmailNotifier{Email: "test@example.com"},
		SMSNotifier{Phone: "+1234567890"},
		SlackNotifier{Channel: "#test"},
	}

	// Just verify interface is satisfied
	for _, n := range notifiers {
		err := n.Notify("test")
		if err != nil {
			t.Errorf("Notify returned error: %v", err)
		}
	}
}

func TestByAgeSort(t *testing.T) {
	people := ByAge{
		{Name: "Bob", Age: 31},
		{Name: "Alice", Age: 25},
		{Name: "Charlie", Age: 28},
	}

	sort.Sort(people)

	if people[0].Age != 25 {
		t.Errorf("First person age = %d; want 25", people[0].Age)
	}

	if people[2].Age != 31 {
		t.Errorf("Last person age = %d; want 31", people[2].Age)
	}
}

func TestStringReader(t *testing.T) {
	sr := &StringReader{data: "hello"}
	buf := make([]byte, 3)

	n, err := sr.Read(buf)
	if err != nil {
		t.Errorf("Read returned error: %v", err)
	}

	if n != 3 {
		t.Errorf("Read n = %d; want 3", n)
	}

	if string(buf) != "hel" {
		t.Errorf("Read buf = %q; want hel", string(buf))
	}
}

func TestTypeAssertion(t *testing.T) {
	var i interface{} = "hello"

	// Successful assertion
	str, ok := i.(string)
	if !ok {
		t.Error("Type assertion for string should succeed")
	}
	if str != "hello" {
		t.Errorf("str = %q; want hello", str)
	}

	// Failed assertion
	_, ok = i.(int)
	if ok {
		t.Error("Type assertion for int should fail")
	}
}

func TestNilInterface(t *testing.T) {
	var shape Shape
	if shape != nil {
		t.Error("Uninitialized interface should be nil")
	}
}

// Helper function
func containsSubstring(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Benchmark
func BenchmarkShapeArea(b *testing.B) {
	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 4, Height: 3},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		TotalArea(shapes)
	}
}
