// Package main demonstrates Go variable declarations and usage
package main

import "fmt"

// Package-level variables
var (
	packageVar    = "I'm a package-level variable"
	uninitializedInt int    // Zero value: 0
	uninitializedStr string // Zero value: ""
)

// Constants - immutable values known at compile time
const (
	Pi       = 3.14159
	MaxUsers = 100
	AppName  = "GoExamples"
)

// Typed constants
const (
	StatusActive   int = 1
	StatusInactive int = 0
)

// iota - auto-incrementing constant generator
const (
	Sunday = iota // 0
	Monday        // 1
	Tuesday       // 2
	Wednesday     // 3
	Thursday      // 4
	Friday        // 5
	Saturday      // 6
)

func main() {
	// ===================
	// Variable Declaration
	// ===================

	// Method 1: var keyword with explicit type
	var name string = "John"
	var age int = 30

	// Method 2: var with type inference
	var city = "New York" // Go infers string type

	// Method 3: Short declaration (most common inside functions)
	country := "USA" // := declares and initializes

	// Method 4: Multiple variables
	var x, y, z int = 1, 2, 3
	a, b, c := "hello", 42, true

	// ===================
	// Zero Values
	// ===================
	// Uninitialized variables get zero values
	var defaultInt int         // 0
	var defaultFloat float64   // 0.0
	var defaultString string   // ""
	var defaultBool bool       // false
	var defaultPointer *int    // nil

	fmt.Println("=== Variable Declarations ===")
	fmt.Printf("name: %s, age: %d\n", name, age)
	fmt.Printf("city: %s, country: %s\n", city, country)
	fmt.Printf("x, y, z: %d, %d, %d\n", x, y, z)
	fmt.Printf("a, b, c: %s, %d, %t\n", a, b, c)

	fmt.Println("\n=== Zero Values ===")
	fmt.Printf("int: %d, float: %f, string: %q, bool: %t, pointer: %v\n",
		defaultInt, defaultFloat, defaultString, defaultBool, defaultPointer)

	// ===================
	// Constants
	// ===================
	fmt.Println("\n=== Constants ===")
	fmt.Printf("Pi: %f, MaxUsers: %d, AppName: %s\n", Pi, MaxUsers, AppName)
	fmt.Printf("Wednesday (iota): %d\n", Wednesday)

	// ===================
	// Variable Reassignment
	// ===================
	fmt.Println("\n=== Reassignment ===")
	counter := 0
	fmt.Printf("counter before: %d\n", counter)
	counter = 10 // Note: = not := for reassignment
	fmt.Printf("counter after: %d\n", counter)

	// Multiple assignment (swap)
	first, second := 1, 2
	first, second = second, first
	fmt.Printf("After swap: first=%d, second=%d\n", first, second)

	// ===================
	// Blank Identifier
	// ===================
	fmt.Println("\n=== Blank Identifier ===")
	// Use _ to ignore values
	value, _ := GetValueAndError()
	fmt.Printf("value (error ignored): %d\n", value)

	// ===================
	// Variable Scope
	// ===================
	fmt.Println("\n=== Variable Scope ===")
	fmt.Printf("Package variable: %s\n", packageVar)

	// Block scope
	{
		blockVar := "I'm only visible in this block"
		fmt.Printf("Block variable: %s\n", blockVar)
	}
	// blockVar is not accessible here

	// Shadowing - inner scope can shadow outer scope
	shadow := "outer"
	{
		shadow := "inner" // This shadows the outer shadow
		fmt.Printf("Inner shadow: %s\n", shadow)
	}
	fmt.Printf("Outer shadow: %s\n", shadow)
}

// GetValueAndError demonstrates returning multiple values
func GetValueAndError() (int, error) {
	return 42, nil
}

// DemonstrateVariables shows various variable examples
func DemonstrateVariables() (string, int, bool) {
	name := "example"
	count := 10
	active := true
	return name, count, active
}
