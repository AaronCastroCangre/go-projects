// Package main demonstrates Go pointers
package main

import (
	"fmt"
)

func main() {
	// ===================
	// Pointer Basics
	// ===================
	fmt.Println("=== Pointer Basics ===")

	// Declare a variable
	x := 42
	fmt.Printf("x = %d, address: %p\n", x, &x)

	// Create a pointer using & (address-of operator)
	ptr := &x
	fmt.Printf("ptr = %p, *ptr = %d\n", ptr, *ptr)

	// Dereference using * to get/set the value
	*ptr = 100
	fmt.Printf("After *ptr = 100: x = %d\n", x)

	// ===================
	// Zero Value of Pointers
	// ===================
	fmt.Println("\n=== Zero Value ===")

	var nilPtr *int
	fmt.Printf("Nil pointer: %v, is nil: %t\n", nilPtr, nilPtr == nil)

	// Dereferencing nil pointer causes panic!
	// *nilPtr = 10 // This would panic

	// ===================
	// Creating Pointers
	// ===================
	fmt.Println("\n=== Creating Pointers ===")

	// Method 1: Using & operator
	value := 42
	ptr1 := &value
	fmt.Printf("Method 1 (& operator): %p -> %d\n", ptr1, *ptr1)

	// Method 2: Using new()
	ptr2 := new(int) // Allocates zeroed memory, returns pointer
	*ptr2 = 100
	fmt.Printf("Method 2 (new): %p -> %d\n", ptr2, *ptr2)

	// Method 3: Composite literal
	ptr3 := &[]int{1, 2, 3}
	fmt.Printf("Method 3 (literal): %p -> %v\n", ptr3, *ptr3)

	// ===================
	// Pointers and Functions
	// ===================
	fmt.Println("\n=== Pointers and Functions ===")

	// Pass by value (no effect on original)
	num := 10
	incrementByValue(num)
	fmt.Printf("After incrementByValue: %d (unchanged)\n", num)

	// Pass by pointer (modifies original)
	incrementByPointer(&num)
	fmt.Printf("After incrementByPointer: %d (changed)\n", num)

	// Return pointer from function
	result := createNumber(42)
	fmt.Printf("Created number: %d\n", *result)

	// ===================
	// Pointers to Structs
	// ===================
	fmt.Println("\n=== Pointers to Structs ===")

	type Person struct {
		Name string
		Age  int
	}

	// Create struct and pointer
	person := Person{Name: "Alice", Age: 30}
	personPtr := &person

	// Access fields through pointer (automatic dereferencing)
	fmt.Printf("Name: %s (via pointer)\n", personPtr.Name)

	// Explicit dereferencing (same result)
	fmt.Printf("Age: %d (explicit deref)\n", (*personPtr).Age)

	// Modify through pointer
	personPtr.Age = 31
	fmt.Printf("After modification: %+v\n", person)

	// Create pointer to new struct
	personPtr2 := &Person{Name: "Bob", Age: 25}
	fmt.Printf("New person: %+v\n", *personPtr2)

	// ===================
	// Pointer Receivers
	// ===================
	fmt.Println("\n=== Pointer Receivers ===")

	counter := Counter{value: 0}
	fmt.Printf("Initial: %d\n", counter.Value())

	counter.Increment()
	counter.Increment()
	fmt.Printf("After 2 increments: %d\n", counter.Value())

	counter.Add(10)
	fmt.Printf("After Add(10): %d\n", counter.Value())

	// Reset
	counter.Reset()
	fmt.Printf("After Reset: %d\n", counter.Value())

	// ===================
	// Pointer to Pointer
	// ===================
	fmt.Println("\n=== Pointer to Pointer ===")

	a := 10
	ptrA := &a
	ptrPtrA := &ptrA

	fmt.Printf("a = %d\n", a)
	fmt.Printf("*ptrA = %d\n", *ptrA)
	fmt.Printf("**ptrPtrA = %d\n", **ptrPtrA)

	**ptrPtrA = 20
	fmt.Printf("After **ptrPtrA = 20: a = %d\n", a)

	// ===================
	// Pointers and Slices
	// ===================
	fmt.Println("\n=== Pointers and Slices ===")

	// Slices are already reference types
	slice := []int{1, 2, 3}
	modifySlice(slice)
	fmt.Printf("After modifySlice: %v\n", slice)

	// Pointer to slice (rarely needed)
	appendToSlice(&slice, 4, 5)
	fmt.Printf("After appendToSlice: %v\n", slice)

	// ===================
	// Pointers and Maps
	// ===================
	fmt.Println("\n=== Pointers and Maps ===")

	// Maps are already reference types
	m := map[string]int{"a": 1}
	modifyMap(m)
	fmt.Printf("After modifyMap: %v\n", m)

	// ===================
	// Nil Pointer Checks
	// ===================
	fmt.Println("\n=== Nil Pointer Checks ===")

	var maybeNil *int
	safeValue := SafeDereference(maybeNil, 42)
	fmt.Printf("SafeDereference(nil, 42) = %d\n", safeValue)

	notNil := 100
	safeValue = SafeDereference(&notNil, 42)
	fmt.Printf("SafeDereference(&100, 42) = %d\n", safeValue)

	// ===================
	// Practical Examples
	// ===================
	fmt.Println("\n=== Practical Examples ===")

	// Swap using pointers
	x1, y1 := 10, 20
	fmt.Printf("Before swap: x=%d, y=%d\n", x1, y1)
	Swap(&x1, &y1)
	fmt.Printf("After swap: x=%d, y=%d\n", x1, y1)

	// Optional parameters pattern
	config := Config{}
	SetHost(&config, "localhost")
	SetPort(&config, 8080)
	fmt.Printf("Config: %+v\n", config)

	// Linked list example
	list := &Node{Value: 1, Next: &Node{Value: 2, Next: &Node{Value: 3}}}
	fmt.Print("Linked list: ")
	PrintList(list)
}

// incrementByValue receives a copy (doesn't modify original)
func incrementByValue(n int) {
	n++
}

// incrementByPointer receives a pointer (modifies original)
func incrementByPointer(n *int) {
	*n++
}

// createNumber returns a pointer to a new int
func createNumber(n int) *int {
	result := n
	return &result
}

// Counter demonstrates pointer receivers
type Counter struct {
	value int
}

// Value returns the current count (value receiver - read only)
func (c Counter) Value() int {
	return c.value
}

// Increment increases the counter (pointer receiver - can modify)
func (c *Counter) Increment() {
	c.value++
}

// Add adds n to the counter
func (c *Counter) Add(n int) {
	c.value += n
}

// Reset sets the counter to zero
func (c *Counter) Reset() {
	c.value = 0
}

// modifySlice modifies slice elements (slices are reference types)
func modifySlice(s []int) {
	if len(s) > 0 {
		s[0] = 999
	}
}

// appendToSlice needs pointer to modify the slice header
func appendToSlice(s *[]int, values ...int) {
	*s = append(*s, values...)
}

// modifyMap modifies map (maps are reference types)
func modifyMap(m map[string]int) {
	m["b"] = 2
}

// SafeDereference safely dereferences a pointer with a default value
func SafeDereference(ptr *int, defaultVal int) int {
	if ptr == nil {
		return defaultVal
	}
	return *ptr
}

// Swap swaps two integers using pointers
func Swap(a, b *int) {
	*a, *b = *b, *a
}

// Config for optional parameters example
type Config struct {
	Host string
	Port int
}

// SetHost sets the host
func SetHost(c *Config, host string) {
	c.Host = host
}

// SetPort sets the port
func SetPort(c *Config, port int) {
	c.Port = port
}

// Node represents a linked list node
type Node struct {
	Value int
	Next  *Node
}

// PrintList prints all values in the linked list
func PrintList(head *Node) {
	current := head
	for current != nil {
		fmt.Printf("%d ", current.Value)
		current = current.Next
	}
	fmt.Println()
}

// ListLength returns the length of a linked list
func ListLength(head *Node) int {
	length := 0
	current := head
	for current != nil {
		length++
		current = current.Next
	}
	return length
}

// FindInList finds a value in the linked list
func FindInList(head *Node, value int) *Node {
	current := head
	for current != nil {
		if current.Value == value {
			return current
		}
		current = current.Next
	}
	return nil
}
