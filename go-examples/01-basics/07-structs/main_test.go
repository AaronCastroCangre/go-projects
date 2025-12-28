package main

import (
	"encoding/json"
	"testing"
)

func TestRectangleWidth(t *testing.T) {
	rect := Rectangle{
		TopLeft:     Point{0, 10},
		BottomRight: Point{10, 0},
	}

	width := rect.Width()
	if width != 10 {
		t.Errorf("Width() = %f; want 10", width)
	}
}

func TestRectangleHeight(t *testing.T) {
	rect := Rectangle{
		TopLeft:     Point{0, 10},
		BottomRight: Point{10, 0},
	}

	height := rect.Height()
	if height != 10 {
		t.Errorf("Height() = %f; want 10", height)
	}
}

func TestRectangleArea(t *testing.T) {
	tests := []struct {
		name     string
		rect     Rectangle
		expected float64
	}{
		{
			name: "10x10 square",
			rect: Rectangle{
				TopLeft:     Point{0, 10},
				BottomRight: Point{10, 0},
			},
			expected: 100,
		},
		{
			name: "5x3 rectangle",
			rect: Rectangle{
				TopLeft:     Point{0, 3},
				BottomRight: Point{5, 0},
			},
			expected: 15,
		},
		{
			name: "zero area",
			rect: Rectangle{
				TopLeft:     Point{0, 0},
				BottomRight: Point{0, 0},
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			area := tt.rect.Area()
			if area != tt.expected {
				t.Errorf("Area() = %f; want %f", area, tt.expected)
			}
		})
	}
}

func TestRectangleTranslate(t *testing.T) {
	rect := Rectangle{
		TopLeft:     Point{0, 10},
		BottomRight: Point{10, 0},
	}

	rect.Translate(5, 5)

	if rect.TopLeft.X != 5 || rect.TopLeft.Y != 15 {
		t.Errorf("TopLeft after translate = %+v; want {5, 15}", rect.TopLeft)
	}

	if rect.BottomRight.X != 15 || rect.BottomRight.Y != 5 {
		t.Errorf("BottomRight after translate = %+v; want {15, 5}", rect.BottomRight)
	}
}

func TestPersonFullName(t *testing.T) {
	p := Person{FirstName: "John", LastName: "Doe"}

	fullName := p.FullName()
	expected := "John Doe"

	if fullName != expected {
		t.Errorf("FullName() = %q; want %q", fullName, expected)
	}
}

func TestPersonIsAdult(t *testing.T) {
	tests := []struct {
		age      int
		expected bool
	}{
		{17, false},
		{18, true},
		{21, true},
		{0, false},
	}

	for _, tt := range tests {
		p := Person{Age: tt.age}
		result := p.IsAdult()
		if result != tt.expected {
			t.Errorf("IsAdult() for age %d = %t; want %t", tt.age, result, tt.expected)
		}
	}
}

func TestPersonBirthday(t *testing.T) {
	p := Person{Age: 25}

	p.Birthday()

	if p.Age != 26 {
		t.Errorf("Age after Birthday() = %d; want 26", p.Age)
	}
}

func TestNewPerson(t *testing.T) {
	p := NewPerson("Alice", "Smith", 30)

	if p.FirstName != "Alice" {
		t.Errorf("FirstName = %q; want Alice", p.FirstName)
	}

	if p.LastName != "Smith" {
		t.Errorf("LastName = %q; want Smith", p.LastName)
	}

	if p.Age != 30 {
		t.Errorf("Age = %d; want 30", p.Age)
	}
}

func TestNewPersonWithValidation(t *testing.T) {
	// Valid case
	p, err := NewPersonWithValidation("John", "Doe", 25)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if p.FirstName != "John" {
		t.Errorf("FirstName = %q; want John", p.FirstName)
	}

	// Empty first name
	_, err = NewPersonWithValidation("", "Doe", 25)
	if err == nil {
		t.Error("Expected error for empty first name")
	}

	// Empty last name
	_, err = NewPersonWithValidation("John", "", 25)
	if err == nil {
		t.Error("Expected error for empty last name")
	}

	// Negative age
	_, err = NewPersonWithValidation("John", "Doe", -5)
	if err == nil {
		t.Error("Expected error for negative age")
	}
}

func TestPersonString(t *testing.T) {
	p := Person{FirstName: "Jane", LastName: "Doe", Age: 28}

	str := p.String()
	expected := "Jane Doe (age 28)"

	if str != expected {
		t.Errorf("String() = %q; want %q", str, expected)
	}
}

func TestUserJSONSerialization(t *testing.T) {
	user := User{
		ID:       1,
		Username: "testuser",
		Email:    "test@example.com",
		Password: "secret",
		IsActive: true,
	}

	jsonBytes, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	jsonStr := string(jsonBytes)

	// Password should not be in JSON
	if contains(jsonStr, "secret") {
		t.Error("Password should not be included in JSON")
	}

	// Other fields should be present
	if !contains(jsonStr, "testuser") {
		t.Error("Username should be in JSON")
	}
}

func TestUserJSONDeserialization(t *testing.T) {
	jsonStr := `{"id": 2, "username": "janedoe", "email": "jane@example.com", "is_active": true}`

	var user User
	err := json.Unmarshal([]byte(jsonStr), &user)
	if err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if user.ID != 2 {
		t.Errorf("ID = %d; want 2", user.ID)
	}

	if user.Username != "janedoe" {
		t.Errorf("Username = %q; want janedoe", user.Username)
	}

	if !user.IsActive {
		t.Error("IsActive should be true")
	}
}

func TestPointComparison(t *testing.T) {
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 1, Y: 2}
	p3 := Point{X: 3, Y: 4}

	if p1 != p2 {
		t.Error("p1 should equal p2")
	}

	if p1 == p3 {
		t.Error("p1 should not equal p3")
	}
}

func TestStructZeroValue(t *testing.T) {
	var p Person

	if p.FirstName != "" {
		t.Errorf("FirstName zero value should be empty string, got %q", p.FirstName)
	}

	if p.Age != 0 {
		t.Errorf("Age zero value should be 0, got %d", p.Age)
	}
}

// Helper function
func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Benchmark
func BenchmarkRectangleArea(b *testing.B) {
	rect := Rectangle{
		TopLeft:     Point{0, 100},
		BottomRight: Point{100, 0},
	}

	for i := 0; i < b.N; i++ {
		rect.Area()
	}
}
