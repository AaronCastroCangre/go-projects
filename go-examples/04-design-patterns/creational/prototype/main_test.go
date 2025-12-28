package main

import (
	"reflect"
	"testing"
)

func TestDocumentClone(t *testing.T) {
	original := &Document{
		Title:   "Test",
		Content: "Content",
		Author:  "Author",
		Metadata: map[string]string{
			"key": "value",
		},
	}

	clone := original.Clone().(*Document)

	// Verify values are equal
	if clone.Title != original.Title {
		t.Errorf("Title = %q; want %q", clone.Title, original.Title)
	}

	// Verify it's a different object
	if clone == original {
		t.Error("clone should be a different object")
	}

	// Verify deep copy of map
	clone.Metadata["key"] = "modified"
	if original.Metadata["key"] == "modified" {
		t.Error("modifying clone should not affect original")
	}
}

func TestRectangleClone(t *testing.T) {
	original := &Rectangle{Width: 10, Height: 5, Color: "red"}

	clone := original.Clone().(*Rectangle)

	if clone.Width != original.Width {
		t.Errorf("Width = %.1f; want %.1f", clone.Width, original.Width)
	}

	if clone == original {
		t.Error("clone should be a different object")
	}

	// Modify clone
	clone.Color = "blue"
	if original.Color == "blue" {
		t.Error("modifying clone should not affect original")
	}
}

func TestCircleClone(t *testing.T) {
	original := &Circle{Radius: 5, Color: "green"}

	clone := original.Clone().(*Circle)

	if clone.Radius != original.Radius {
		t.Errorf("Radius = %.1f; want %.1f", clone.Radius, original.Radius)
	}

	if clone == original {
		t.Error("clone should be a different object")
	}
}

func TestRectangleArea(t *testing.T) {
	rect := &Rectangle{Width: 10, Height: 5, Color: "red"}

	area := rect.GetArea()
	expected := 50.0

	if area != expected {
		t.Errorf("GetArea() = %.1f; want %.1f", area, expected)
	}
}

func TestCircleArea(t *testing.T) {
	circle := &Circle{Radius: 1, Color: "red"}

	area := circle.GetArea()

	if area < 3.14 || area > 3.15 {
		t.Errorf("GetArea() = %.5f; want ~3.14159", area)
	}
}

func TestShapeRegistryRegister(t *testing.T) {
	registry := NewShapeRegistry()

	registry.Register("test-rect", &Rectangle{Width: 1, Height: 1, Color: "red"})

	if len(registry.shapes) != 1 {
		t.Errorf("expected 1 shape, got %d", len(registry.shapes))
	}
}

func TestShapeRegistryGet(t *testing.T) {
	registry := NewShapeRegistry()
	original := &Rectangle{Width: 10, Height: 5, Color: "red"}
	registry.Register("rect", original)

	clone := registry.Get("rect")

	if clone == nil {
		t.Fatal("Get should return a shape")
	}

	// Should be a clone, not the original
	if clone == original {
		t.Error("Get should return a clone, not the original")
	}

	// Values should be equal
	rect := clone.(*Rectangle)
	if rect.Width != original.Width {
		t.Errorf("Width = %.1f; want %.1f", rect.Width, original.Width)
	}
}

func TestShapeRegistryGetNonExistent(t *testing.T) {
	registry := NewShapeRegistry()

	result := registry.Get("nonexistent")

	if result != nil {
		t.Error("Get for nonexistent shape should return nil")
	}
}

func TestShapeRegistryList(t *testing.T) {
	registry := NewShapeRegistry()
	registry.Register("a", &Rectangle{})
	registry.Register("b", &Circle{})

	list := registry.List()

	if len(list) != 2 {
		t.Errorf("List should have 2 items, got %d", len(list))
	}
}

func TestEmployeeClone(t *testing.T) {
	original := &Employee{
		ID:       1,
		Name:     "Test",
		Position: "Dev",
		Address: &Address{
			Street:  "123 Main",
			City:    "NYC",
			Country: "USA",
		},
		Skills: []string{"Go", "Python"},
	}

	clone := original.Clone()

	// Verify it's a different object
	if clone == original {
		t.Error("clone should be a different object")
	}

	// Verify values
	if clone.Name != original.Name {
		t.Errorf("Name = %q; want %q", clone.Name, original.Name)
	}

	// Verify deep copy of address
	clone.Address.City = "LA"
	if original.Address.City == "LA" {
		t.Error("modifying clone address should not affect original")
	}

	// Verify deep copy of skills
	clone.Skills = append(clone.Skills, "Java")
	if len(original.Skills) != 2 {
		t.Error("modifying clone skills should not affect original")
	}
}

func TestEmployeeCloneNilAddress(t *testing.T) {
	original := &Employee{
		ID:      1,
		Name:    "Test",
		Address: nil,
	}

	clone := original.Clone()

	if clone.Address != nil {
		t.Error("clone address should be nil when original is nil")
	}
}

func TestConfigClone(t *testing.T) {
	original := &Config{
		AppName:    "App",
		Version:    "1.0",
		Debug:      false,
		MaxWorkers: 4,
		Connections: map[string]string{
			"db": "postgres://localhost",
		},
		Features: []string{"auth"},
	}

	clone := original.Clone()

	// Verify it's a different object
	if clone == original {
		t.Error("clone should be a different object")
	}

	// Verify deep copy of connections
	clone.Connections["db"] = "modified"
	if original.Connections["db"] == "modified" {
		t.Error("modifying clone connections should not affect original")
	}

	// Verify deep copy of features
	clone.Features = append(clone.Features, "api")
	if len(original.Features) != 1 {
		t.Error("modifying clone features should not affect original")
	}
}

func TestConfigWithDebug(t *testing.T) {
	original := &Config{Debug: false}

	clone := original.WithDebug(true)

	if !clone.Debug {
		t.Error("WithDebug(true) should set Debug to true")
	}

	if original.Debug {
		t.Error("original should not be modified")
	}
}

func TestConfigWithMaxWorkers(t *testing.T) {
	original := &Config{MaxWorkers: 4}

	clone := original.WithMaxWorkers(16)

	if clone.MaxWorkers != 16 {
		t.Errorf("MaxWorkers = %d; want 16", clone.MaxWorkers)
	}

	if original.MaxWorkers != 4 {
		t.Error("original should not be modified")
	}
}

func TestConfigChainedMethods(t *testing.T) {
	original := &Config{
		Debug:      false,
		MaxWorkers: 4,
	}

	modified := original.WithDebug(true).WithMaxWorkers(8)

	if !modified.Debug || modified.MaxWorkers != 8 {
		t.Error("chained methods should work correctly")
	}

	if original.Debug || original.MaxWorkers != 4 {
		t.Error("original should not be modified")
	}
}

func TestDeepCopyPreservesValues(t *testing.T) {
	original := &Employee{
		ID:       1,
		Name:     "Test",
		Position: "Developer",
		Address: &Address{
			Street:  "123 Main St",
			City:    "NYC",
			Country: "USA",
		},
		Skills: []string{"Go", "Python", "JavaScript"},
	}

	clone := original.Clone()

	// Check all fields match
	if clone.ID != original.ID {
		t.Errorf("ID mismatch")
	}
	if clone.Name != original.Name {
		t.Errorf("Name mismatch")
	}
	if clone.Position != original.Position {
		t.Errorf("Position mismatch")
	}
	if clone.Address.Street != original.Address.Street {
		t.Errorf("Address.Street mismatch")
	}
	if !reflect.DeepEqual(clone.Skills, original.Skills) {
		t.Errorf("Skills mismatch")
	}
}

// Benchmark

func BenchmarkDocumentClone(b *testing.B) {
	doc := &Document{
		Title:   "Test",
		Content: "Content",
		Author:  "Author",
		Metadata: map[string]string{
			"key1": "value1",
			"key2": "value2",
		},
	}

	for i := 0; i < b.N; i++ {
		doc.Clone()
	}
}

func BenchmarkEmployeeClone(b *testing.B) {
	emp := &Employee{
		ID:       1,
		Name:     "Test",
		Position: "Dev",
		Address: &Address{
			Street:  "123 Main",
			City:    "NYC",
			Country: "USA",
		},
		Skills: []string{"Go", "Python", "JavaScript"},
	}

	for i := 0; i < b.N; i++ {
		emp.Clone()
	}
}
