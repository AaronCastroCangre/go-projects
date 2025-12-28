// Package main demonstrates the Prototype pattern
// Prototype creates new objects by cloning existing ones
package main

import (
	"fmt"
)

// ===================
// Prototype Interface
// ===================

// Cloneable interface that all prototypes must implement
type Cloneable interface {
	Clone() Cloneable
}

// ===================
// Concrete Prototypes
// ===================

// Document represents a document that can be cloned
type Document struct {
	Title    string
	Content  string
	Author   string
	Metadata map[string]string
}

// Clone creates a deep copy of the document
func (d *Document) Clone() Cloneable {
	// Deep copy the metadata map
	metadata := make(map[string]string)
	for k, v := range d.Metadata {
		metadata[k] = v
	}

	return &Document{
		Title:    d.Title,
		Content:  d.Content,
		Author:   d.Author,
		Metadata: metadata,
	}
}

// String returns a string representation
func (d *Document) String() string {
	return fmt.Sprintf("Document{Title: %q, Author: %q}", d.Title, d.Author)
}

// ===================
// Shape Prototypes
// ===================

// Shape interface with Clone method
type Shape interface {
	Clone() Shape
	GetInfo() string
	GetArea() float64
}

// Rectangle is a concrete shape
type Rectangle struct {
	Width  float64
	Height float64
	Color  string
}

// Clone creates a copy of the rectangle
func (r *Rectangle) Clone() Shape {
	return &Rectangle{
		Width:  r.Width,
		Height: r.Height,
		Color:  r.Color,
	}
}

// GetInfo returns shape information
func (r *Rectangle) GetInfo() string {
	return fmt.Sprintf("Rectangle[%.1fx%.1f, %s]", r.Width, r.Height, r.Color)
}

// GetArea returns the area
func (r *Rectangle) GetArea() float64 {
	return r.Width * r.Height
}

// Circle is a concrete shape
type Circle struct {
	Radius float64
	Color  string
}

// Clone creates a copy of the circle
func (c *Circle) Clone() Shape {
	return &Circle{
		Radius: c.Radius,
		Color:  c.Color,
	}
}

// GetInfo returns shape information
func (c *Circle) GetInfo() string {
	return fmt.Sprintf("Circle[r=%.1f, %s]", c.Radius, c.Color)
}

// GetArea returns the area
func (c *Circle) GetArea() float64 {
	return 3.14159 * c.Radius * c.Radius
}

// ===================
// Prototype Registry
// ===================

// ShapeRegistry stores and manages shape prototypes
type ShapeRegistry struct {
	shapes map[string]Shape
}

// NewShapeRegistry creates a new registry
func NewShapeRegistry() *ShapeRegistry {
	return &ShapeRegistry{
		shapes: make(map[string]Shape),
	}
}

// Register adds a shape prototype
func (r *ShapeRegistry) Register(name string, shape Shape) {
	r.shapes[name] = shape
}

// Get retrieves a clone of a registered shape
func (r *ShapeRegistry) Get(name string) Shape {
	if shape, ok := r.shapes[name]; ok {
		return shape.Clone()
	}
	return nil
}

// List returns all registered shape names
func (r *ShapeRegistry) List() []string {
	names := make([]string, 0, len(r.shapes))
	for name := range r.shapes {
		names = append(names, name)
	}
	return names
}

// ===================
// Complex Object
// ===================

// Employee with nested structures
type Employee struct {
	ID       int
	Name     string
	Position string
	Address  *Address
	Skills   []string
}

// Address represents an address
type Address struct {
	Street  string
	City    string
	Country string
}

// Clone creates a deep copy of the employee
func (e *Employee) Clone() *Employee {
	// Deep copy skills slice
	skills := make([]string, len(e.Skills))
	copy(skills, e.Skills)

	// Deep copy address
	var address *Address
	if e.Address != nil {
		address = &Address{
			Street:  e.Address.Street,
			City:    e.Address.City,
			Country: e.Address.Country,
		}
	}

	return &Employee{
		ID:       e.ID,
		Name:     e.Name,
		Position: e.Position,
		Address:  address,
		Skills:   skills,
	}
}

// String returns a string representation
func (e *Employee) String() string {
	return fmt.Sprintf("Employee{ID: %d, Name: %q, Position: %q}", e.ID, e.Name, e.Position)
}

// ===================
// Configuration Prototype
// ===================

// Config represents application configuration
type Config struct {
	AppName     string
	Version     string
	Debug       bool
	MaxWorkers  int
	Connections map[string]string
	Features    []string
}

// Clone creates a deep copy of the config
func (c *Config) Clone() *Config {
	// Deep copy connections map
	connections := make(map[string]string)
	for k, v := range c.Connections {
		connections[k] = v
	}

	// Deep copy features slice
	features := make([]string, len(c.Features))
	copy(features, c.Features)

	return &Config{
		AppName:     c.AppName,
		Version:     c.Version,
		Debug:       c.Debug,
		MaxWorkers:  c.MaxWorkers,
		Connections: connections,
		Features:    features,
	}
}

// WithDebug returns a clone with debug enabled
func (c *Config) WithDebug(debug bool) *Config {
	clone := c.Clone()
	clone.Debug = debug
	return clone
}

// WithMaxWorkers returns a clone with specified workers
func (c *Config) WithMaxWorkers(workers int) *Config {
	clone := c.Clone()
	clone.MaxWorkers = workers
	return clone
}

func main() {
	fmt.Println("=== Prototype Pattern ===")
	fmt.Println("Create objects by cloning existing ones")
	fmt.Println()

	// ===================
	// Document Cloning
	// ===================
	fmt.Println("=== Document Cloning ===")

	original := &Document{
		Title:   "Report Template",
		Content: "This is the template content...",
		Author:  "System",
		Metadata: map[string]string{
			"version": "1.0",
			"type":    "template",
		},
	}

	// Clone and modify
	clone := original.Clone().(*Document)
	clone.Title = "Q4 Report"
	clone.Author = "John"
	clone.Metadata["version"] = "1.1"

	fmt.Printf("Original: %s, metadata: %v\n", original, original.Metadata)
	fmt.Printf("Clone: %s, metadata: %v\n", clone, clone.Metadata)

	// ===================
	// Shape Registry
	// ===================
	fmt.Println("\n=== Shape Registry ===")

	registry := NewShapeRegistry()

	// Register prototypes
	registry.Register("small-red-rect", &Rectangle{Width: 10, Height: 5, Color: "red"})
	registry.Register("large-blue-rect", &Rectangle{Width: 100, Height: 50, Color: "blue"})
	registry.Register("unit-circle", &Circle{Radius: 1, Color: "white"})
	registry.Register("big-green-circle", &Circle{Radius: 50, Color: "green"})

	fmt.Printf("Registered shapes: %v\n", registry.List())

	// Get clones
	rect1 := registry.Get("small-red-rect")
	rect2 := registry.Get("small-red-rect")

	fmt.Printf("Shape 1: %s (Area: %.1f)\n", rect1.GetInfo(), rect1.GetArea())
	fmt.Printf("Shape 2: %s (Area: %.1f)\n", rect2.GetInfo(), rect2.GetArea())
	fmt.Printf("Same object? %v\n", rect1 == rect2)

	// Modify clone
	if r, ok := rect2.(*Rectangle); ok {
		r.Color = "yellow"
		r.Width = 20
	}
	fmt.Printf("Modified Shape 2: %s\n", rect2.GetInfo())
	fmt.Printf("Original Shape 1: %s\n", rect1.GetInfo())

	// ===================
	// Employee Cloning
	// ===================
	fmt.Println("\n=== Employee Cloning ===")

	template := &Employee{
		ID:       0,
		Name:     "New Employee",
		Position: "Developer",
		Address: &Address{
			Street:  "123 Main St",
			City:    "New York",
			Country: "USA",
		},
		Skills: []string{"Go", "Python"},
	}

	emp1 := template.Clone()
	emp1.ID = 1
	emp1.Name = "Alice"
	emp1.Skills = append(emp1.Skills, "JavaScript")

	emp2 := template.Clone()
	emp2.ID = 2
	emp2.Name = "Bob"
	emp2.Position = "Senior Developer"
	emp2.Address.City = "San Francisco"

	fmt.Printf("Template: %s, Skills: %v\n", template, template.Skills)
	fmt.Printf("Employee 1: %s, Skills: %v, City: %s\n", emp1, emp1.Skills, emp1.Address.City)
	fmt.Printf("Employee 2: %s, Skills: %v, City: %s\n", emp2, emp2.Skills, emp2.Address.City)

	// ===================
	// Configuration Cloning
	// ===================
	fmt.Println("\n=== Configuration Cloning ===")

	baseConfig := &Config{
		AppName:    "MyApp",
		Version:    "1.0.0",
		Debug:      false,
		MaxWorkers: 4,
		Connections: map[string]string{
			"database": "postgres://localhost/db",
			"cache":    "redis://localhost:6379",
		},
		Features: []string{"auth", "api"},
	}

	devConfig := baseConfig.WithDebug(true).WithMaxWorkers(2)
	prodConfig := baseConfig.WithMaxWorkers(16)

	fmt.Printf("Base Config: Debug=%v, Workers=%d\n", baseConfig.Debug, baseConfig.MaxWorkers)
	fmt.Printf("Dev Config: Debug=%v, Workers=%d\n", devConfig.Debug, devConfig.MaxWorkers)
	fmt.Printf("Prod Config: Debug=%v, Workers=%d\n", prodConfig.Debug, prodConfig.MaxWorkers)
}
