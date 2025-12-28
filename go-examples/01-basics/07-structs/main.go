// Package main demonstrates Go structs
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// ===================
// Basic Struct Definition
// ===================

// Person represents a person with basic info
type Person struct {
	FirstName string
	LastName  string
	Age       int
	Email     string
}

// Address represents a physical address
type Address struct {
	Street  string
	City    string
	State   string
	ZipCode string
	Country string
}

// Employee demonstrates struct embedding (composition)
type Employee struct {
	Person          // Embedded struct (anonymous field)
	Address Address // Named field
	Title   string
	Salary  float64
	HireDate time.Time
}

// Point represents a 2D point
type Point struct {
	X, Y float64
}

// Rectangle represents a rectangle
type Rectangle struct {
	TopLeft     Point
	BottomRight Point
}

// ===================
// Struct with Tags
// ===================

// User demonstrates struct tags for JSON
type User struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email,omitempty"` // Omit if empty
	Password  string `json:"-"`               // Never include in JSON
	CreatedAt time.Time `json:"created_at"`
	IsActive  bool   `json:"is_active"`
}

// Config demonstrates multiple tags
type Config struct {
	Host     string `json:"host" yaml:"host" env:"HOST"`
	Port     int    `json:"port" yaml:"port" env:"PORT"`
	Debug    bool   `json:"debug" yaml:"debug" env:"DEBUG"`
}

func main() {
	// ===================
	// Creating Structs
	// ===================
	fmt.Println("=== Creating Structs ===")

	// Zero value struct
	var p1 Person
	fmt.Printf("Zero value: %+v\n", p1)

	// Literal with field names (recommended)
	p2 := Person{
		FirstName: "Alice",
		LastName:  "Smith",
		Age:       30,
		Email:     "alice@example.com",
	}
	fmt.Printf("With fields: %+v\n", p2)

	// Literal without field names (positional, not recommended)
	p3 := Person{"Bob", "Jones", 25, "bob@example.com"}
	fmt.Printf("Positional: %+v\n", p3)

	// Partial initialization
	p4 := Person{FirstName: "Charlie"}
	fmt.Printf("Partial: %+v\n", p4)

	// Using new (returns pointer)
	p5 := new(Person)
	p5.FirstName = "Diana"
	fmt.Printf("Using new: %+v\n", *p5)

	// ===================
	// Accessing Fields
	// ===================
	fmt.Println("\n=== Accessing Fields ===")

	person := Person{
		FirstName: "Eve",
		LastName:  "Wilson",
		Age:       28,
	}

	fmt.Printf("First name: %s\n", person.FirstName)
	fmt.Printf("Age: %d\n", person.Age)

	// Modify fields
	person.Age = 29
	person.Email = "eve@example.com"
	fmt.Printf("After modification: %+v\n", person)

	// ===================
	// Pointers to Structs
	// ===================
	fmt.Println("\n=== Pointers to Structs ===")

	personPtr := &Person{FirstName: "Frank", Age: 35}

	// Automatic dereferencing
	fmt.Printf("Name: %s (via ptr)\n", personPtr.FirstName)

	// Explicit dereferencing (same result)
	fmt.Printf("Age: %d (explicit deref)\n", (*personPtr).Age)

	// Modify via pointer
	personPtr.Age = 36
	fmt.Printf("After modification: %+v\n", *personPtr)

	// ===================
	// Struct Embedding (Composition)
	// ===================
	fmt.Println("\n=== Struct Embedding ===")

	emp := Employee{
		Person: Person{
			FirstName: "Grace",
			LastName:  "Lee",
			Age:       32,
			Email:     "grace@company.com",
		},
		Address: Address{
			Street:  "123 Main St",
			City:    "San Francisco",
			State:   "CA",
			ZipCode: "94102",
			Country: "USA",
		},
		Title:    "Software Engineer",
		Salary:   120000,
		HireDate: time.Now(),
	}

	// Access embedded fields directly (promoted)
	fmt.Printf("Employee: %s %s\n", emp.FirstName, emp.LastName)
	fmt.Printf("Title: %s\n", emp.Title)
	fmt.Printf("City: %s\n", emp.Address.City)

	// Access through embedded struct name
	fmt.Printf("Email (via Person): %s\n", emp.Person.Email)

	// ===================
	// Methods on Structs
	// ===================
	fmt.Println("\n=== Methods ===")

	rect := Rectangle{
		TopLeft:     Point{0, 10},
		BottomRight: Point{10, 0},
	}

	fmt.Printf("Rectangle: %+v\n", rect)
	fmt.Printf("Width: %.2f\n", rect.Width())
	fmt.Printf("Height: %.2f\n", rect.Height())
	fmt.Printf("Area: %.2f\n", rect.Area())

	// Method with pointer receiver
	rect.Translate(5, 5)
	fmt.Printf("After Translate(5, 5): %+v\n", rect)

	// ===================
	// Anonymous Structs
	// ===================
	fmt.Println("\n=== Anonymous Structs ===")

	// Inline anonymous struct
	config := struct {
		Host string
		Port int
	}{
		Host: "localhost",
		Port: 8080,
	}
	fmt.Printf("Config: %+v\n", config)

	// Anonymous struct in slice
	servers := []struct {
		Name string
		IP   string
	}{
		{"web1", "192.168.1.1"},
		{"web2", "192.168.1.2"},
	}
	fmt.Printf("Servers: %+v\n", servers)

	// ===================
	// Struct Comparison
	// ===================
	fmt.Println("\n=== Struct Comparison ===")

	point1 := Point{X: 1, Y: 2}
	point2 := Point{X: 1, Y: 2}
	point3 := Point{X: 3, Y: 4}

	fmt.Printf("point1 == point2: %t\n", point1 == point2)
	fmt.Printf("point1 == point3: %t\n", point1 == point3)

	// ===================
	// JSON Serialization
	// ===================
	fmt.Println("\n=== JSON Serialization ===")

	user := User{
		ID:        1,
		Username:  "johndoe",
		Email:     "john@example.com",
		Password:  "secret123",
		CreatedAt: time.Now(),
		IsActive:  true,
	}

	jsonBytes, _ := json.MarshalIndent(user, "", "  ")
	fmt.Printf("JSON:\n%s\n", string(jsonBytes))

	// Note: Password is excluded due to json:"-" tag

	// Deserialize
	jsonStr := `{"id": 2, "username": "janedoe", "is_active": true}`
	var user2 User
	json.Unmarshal([]byte(jsonStr), &user2)
	fmt.Printf("Parsed: %+v\n", user2)

	// ===================
	// Constructor Pattern
	// ===================
	fmt.Println("\n=== Constructor Pattern ===")

	newPerson := NewPerson("Henry", "Ford", 50)
	fmt.Printf("New person: %+v\n", newPerson)

	// With validation
	validPerson, err := NewPersonWithValidation("", "Test", -5)
	if err != nil {
		fmt.Printf("Validation error: %v\n", err)
	} else {
		fmt.Printf("Valid person: %+v\n", validPerson)
	}
}

// ===================
// Methods
// ===================

// Width returns the width of the rectangle
func (r Rectangle) Width() float64 {
	return r.BottomRight.X - r.TopLeft.X
}

// Height returns the height of the rectangle
func (r Rectangle) Height() float64 {
	return r.TopLeft.Y - r.BottomRight.Y
}

// Area returns the area of the rectangle
func (r Rectangle) Area() float64 {
	return r.Width() * r.Height()
}

// Translate moves the rectangle by dx and dy
func (r *Rectangle) Translate(dx, dy float64) {
	r.TopLeft.X += dx
	r.TopLeft.Y += dy
	r.BottomRight.X += dx
	r.BottomRight.Y += dy
}

// FullName returns the full name of a person
func (p Person) FullName() string {
	return p.FirstName + " " + p.LastName
}

// IsAdult checks if the person is 18 or older
func (p Person) IsAdult() bool {
	return p.Age >= 18
}

// Birthday increments the person's age
func (p *Person) Birthday() {
	p.Age++
}

// ===================
// Constructor Functions
// ===================

// NewPerson creates a new Person with the given values
func NewPerson(firstName, lastName string, age int) *Person {
	return &Person{
		FirstName: firstName,
		LastName:  lastName,
		Age:       age,
	}
}

// NewPersonWithValidation creates a Person with validation
func NewPersonWithValidation(firstName, lastName string, age int) (*Person, error) {
	if firstName == "" {
		return nil, fmt.Errorf("first name is required")
	}
	if lastName == "" {
		return nil, fmt.Errorf("last name is required")
	}
	if age < 0 {
		return nil, fmt.Errorf("age cannot be negative")
	}
	return &Person{
		FirstName: firstName,
		LastName:  lastName,
		Age:       age,
	}, nil
}

// String implements the Stringer interface for Person
func (p Person) String() string {
	return fmt.Sprintf("%s %s (age %d)", p.FirstName, p.LastName, p.Age)
}
