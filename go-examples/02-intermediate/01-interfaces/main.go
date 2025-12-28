// Package main demonstrates Go interfaces
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ===================
// Basic Interface
// ===================

// Shape defines a geometric shape
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Circle implements Shape
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Rectangle implements Shape
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Triangle implements Shape
type Triangle struct {
	A, B, C float64 // Side lengths
}

func (t Triangle) Area() float64 {
	// Heron's formula
	s := (t.A + t.B + t.C) / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

// ===================
// Multiple Interfaces
// ===================

// Drawable can be drawn
type Drawable interface {
	Draw() string
}

// Colorable has a color
type Colorable interface {
	Color() string
}

// ColoredShape combines multiple interfaces
type ColoredShape interface {
	Shape
	Colorable
}

// ColoredCircle implements ColoredShape
type ColoredCircle struct {
	Circle
	color string
}

func (c ColoredCircle) Color() string {
	return c.color
}

func (c ColoredCircle) Draw() string {
	return fmt.Sprintf("Drawing %s circle with radius %.2f", c.color, c.Radius)
}

// ===================
// Empty Interface
// ===================

// PrintAnything accepts any type
func PrintAnything(v interface{}) {
	fmt.Printf("Value: %v, Type: %T\n", v, v)
}

// Container holds any value
type Container struct {
	value interface{}
}

func (c *Container) Set(v interface{}) {
	c.value = v
}

func (c *Container) Get() interface{} {
	return c.value
}

// ===================
// Type Assertions
// ===================

// DescribeValue uses type assertions
func DescribeValue(v interface{}) string {
	// Single type assertion
	if str, ok := v.(string); ok {
		return fmt.Sprintf("String of length %d: %s", len(str), str)
	}

	// Type switch
	switch val := v.(type) {
	case int:
		return fmt.Sprintf("Integer: %d", val)
	case float64:
		return fmt.Sprintf("Float64: %.2f", val)
	case bool:
		return fmt.Sprintf("Boolean: %t", val)
	case []int:
		return fmt.Sprintf("Int slice with %d elements", len(val))
	case Shape:
		return fmt.Sprintf("Shape with area %.2f", val.Area())
	default:
		return fmt.Sprintf("Unknown type: %T", val)
	}
}

// ===================
// Common Interfaces
// ===================

// Person implements fmt.Stringer
type Person struct {
	Name string
	Age  int
}

func (p Person) String() string {
	return fmt.Sprintf("%s (%d years old)", p.Name, p.Age)
}

// MyError implements error interface
type MyError struct {
	Code    int
	Message string
}

func (e MyError) Error() string {
	return fmt.Sprintf("Error %d: %s", e.Code, e.Message)
}

// ===================
// Interface Composition
// ===================

// Reader interface
type Reader interface {
	Read(p []byte) (n int, err error)
}

// Writer interface
type Writer interface {
	Write(p []byte) (n int, err error)
}

// ReadWriter combines Reader and Writer
type ReadWriter interface {
	Reader
	Writer
}

// StringReader implements Reader
type StringReader struct {
	data string
	pos  int
}

func (sr *StringReader) Read(p []byte) (n int, err error) {
	if sr.pos >= len(sr.data) {
		return 0, fmt.Errorf("EOF")
	}
	n = copy(p, sr.data[sr.pos:])
	sr.pos += n
	return n, nil
}

// ===================
// Interface Satisfaction
// ===================

// Notifier sends notifications
type Notifier interface {
	Notify(message string) error
}

// EmailNotifier implements Notifier
type EmailNotifier struct {
	Email string
}

func (e EmailNotifier) Notify(message string) error {
	fmt.Printf("Sending email to %s: %s\n", e.Email, message)
	return nil
}

// SMSNotifier implements Notifier
type SMSNotifier struct {
	Phone string
}

func (s SMSNotifier) Notify(message string) error {
	fmt.Printf("Sending SMS to %s: %s\n", s.Phone, message)
	return nil
}

// SlackNotifier implements Notifier
type SlackNotifier struct {
	Channel string
}

func (sl SlackNotifier) Notify(message string) error {
	fmt.Printf("Posting to Slack channel %s: %s\n", sl.Channel, message)
	return nil
}

// NotifyAll sends message through all notifiers
func NotifyAll(notifiers []Notifier, message string) {
	for _, n := range notifiers {
		n.Notify(message)
	}
}

func main() {
	// ===================
	// Using Interfaces
	// ===================
	fmt.Println("=== Using Interfaces ===")

	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 4, Height: 3},
		Triangle{A: 3, B: 4, C: 5},
	}

	for _, shape := range shapes {
		fmt.Printf("%T: Area=%.2f, Perimeter=%.2f\n",
			shape, shape.Area(), shape.Perimeter())
	}

	// ===================
	// Interface Variables
	// ===================
	fmt.Println("\n=== Interface Variables ===")

	var shape Shape
	fmt.Printf("Nil interface: %v, is nil: %t\n", shape, shape == nil)

	shape = Circle{Radius: 3}
	fmt.Printf("Circle: Area=%.2f\n", shape.Area())

	shape = Rectangle{Width: 5, Height: 2}
	fmt.Printf("Rectangle: Area=%.2f\n", shape.Area())

	// ===================
	// Empty Interface
	// ===================
	fmt.Println("\n=== Empty Interface ===")

	PrintAnything(42)
	PrintAnything("hello")
	PrintAnything(3.14)
	PrintAnything([]int{1, 2, 3})

	container := &Container{}
	container.Set("hello")
	fmt.Printf("Container value: %v\n", container.Get())

	container.Set(42)
	fmt.Printf("Container value: %v\n", container.Get())

	// ===================
	// Type Assertions
	// ===================
	fmt.Println("\n=== Type Assertions ===")

	fmt.Println(DescribeValue(42))
	fmt.Println(DescribeValue("hello"))
	fmt.Println(DescribeValue(3.14))
	fmt.Println(DescribeValue(Circle{Radius: 5}))

	// Safe type assertion
	var i interface{} = "hello"
	str, ok := i.(string)
	fmt.Printf("Type assertion: value=%q, ok=%t\n", str, ok)

	num, ok := i.(int)
	fmt.Printf("Failed assertion: value=%d, ok=%t\n", num, ok)

	// ===================
	// Stringer Interface
	// ===================
	fmt.Println("\n=== Stringer Interface ===")

	person := Person{Name: "Alice", Age: 30}
	fmt.Println(person) // Uses String() method

	// ===================
	// Error Interface
	// ===================
	fmt.Println("\n=== Error Interface ===")

	err := MyError{Code: 404, Message: "Not Found"}
	fmt.Println(err) // Uses Error() method

	// ===================
	// Interface Composition
	// ===================
	fmt.Println("\n=== Interface Composition ===")

	coloredCircle := ColoredCircle{
		Circle: Circle{Radius: 5},
		color:  "red",
	}
	fmt.Printf("Area: %.2f, Color: %s\n", coloredCircle.Area(), coloredCircle.Color())
	fmt.Println(coloredCircle.Draw())

	// ===================
	// Polymorphism
	// ===================
	fmt.Println("\n=== Polymorphism (Notifiers) ===")

	notifiers := []Notifier{
		EmailNotifier{Email: "user@example.com"},
		SMSNotifier{Phone: "+1234567890"},
		SlackNotifier{Channel: "#general"},
	}

	NotifyAll(notifiers, "Hello, World!")

	// ===================
	// sort.Interface
	// ===================
	fmt.Println("\n=== sort.Interface ===")

	people := ByAge{
		{Name: "Bob", Age: 31},
		{Name: "Alice", Age: 25},
		{Name: "Charlie", Age: 28},
	}

	fmt.Println("Before sort:", people)
	sort.Sort(people)
	fmt.Println("After sort:", people)

	// ===================
	// Interface Best Practices
	// ===================
	fmt.Println("\n=== Interface Best Practices ===")
	fmt.Println("1. Accept interfaces, return structs")
	fmt.Println("2. Keep interfaces small (1-3 methods)")
	fmt.Println("3. Define interfaces where they are used")
	fmt.Println("4. Use interface{} sparingly")
}

// ByAge implements sort.Interface for []Person
type ByAge []Person

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }

// ===================
// Interface Utilities
// ===================

// TotalArea calculates total area of shapes
func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, shape := range shapes {
		total += shape.Area()
	}
	return total
}

// LargestShape finds the shape with largest area
func LargestShape(shapes []Shape) Shape {
	if len(shapes) == 0 {
		return nil
	}
	largest := shapes[0]
	for _, shape := range shapes[1:] {
		if shape.Area() > largest.Area() {
			largest = shape
		}
	}
	return largest
}

// IsShape checks if value implements Shape
func IsShape(v interface{}) bool {
	_, ok := v.(Shape)
	return ok
}

// UpperStringer wraps a Stringer to return uppercase
type UpperStringer struct {
	inner fmt.Stringer
}

func (u UpperStringer) String() string {
	return strings.ToUpper(u.inner.String())
}
