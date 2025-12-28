// Package main demonstrates Go functions
package main

import (
	"errors"
	"fmt"
	"strings"
)

func main() {
	// ===================
	// Basic Functions
	// ===================
	fmt.Println("=== Basic Functions ===")

	result := add(3, 5)
	fmt.Printf("add(3, 5) = %d\n", result)

	greet("World")

	// ===================
	// Multiple Return Values
	// ===================
	fmt.Println("\n=== Multiple Return Values ===")

	sum, product := calculate(4, 5)
	fmt.Printf("calculate(4, 5): sum=%d, product=%d\n", sum, product)

	// Named return values
	quotient, remainder := divide(17, 5)
	fmt.Printf("divide(17, 5): quotient=%d, remainder=%d\n", quotient, remainder)

	// ===================
	// Error Handling Pattern
	// ===================
	fmt.Println("\n=== Error Handling Pattern ===")

	result, err := safeDivide(10, 2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("safeDivide(10, 2) = %d\n", result)
	}

	_, err = safeDivide(10, 0)
	if err != nil {
		fmt.Printf("safeDivide(10, 0) error: %v\n", err)
	}

	// ===================
	// Variadic Functions
	// ===================
	fmt.Println("\n=== Variadic Functions ===")

	fmt.Printf("sum(): %d\n", sumAll())
	fmt.Printf("sum(1): %d\n", sumAll(1))
	fmt.Printf("sum(1, 2, 3): %d\n", sumAll(1, 2, 3))
	fmt.Printf("sum(1, 2, 3, 4, 5): %d\n", sumAll(1, 2, 3, 4, 5))

	// Spread operator with slice
	numbers := []int{10, 20, 30}
	fmt.Printf("sum(slice...): %d\n", sumAll(numbers...))

	// ===================
	// Function as Value
	// ===================
	fmt.Println("\n=== Function as Value ===")

	// Assign function to variable
	operation := add
	fmt.Printf("operation(10, 20) = %d\n", operation(10, 20))

	// Function as parameter
	result = applyOperation(5, 3, add)
	fmt.Printf("applyOperation(5, 3, add) = %d\n", result)

	result = applyOperation(5, 3, multiply)
	fmt.Printf("applyOperation(5, 3, multiply) = %d\n", result)

	// ===================
	// Anonymous Functions
	// ===================
	fmt.Println("\n=== Anonymous Functions ===")

	// Inline anonymous function
	square := func(n int) int {
		return n * n
	}
	fmt.Printf("square(5) = %d\n", square(5))

	// Immediately invoked function expression (IIFE)
	result = func(a, b int) int {
		return a + b
	}(10, 20)
	fmt.Printf("IIFE result = %d\n", result)

	// ===================
	// Closures
	// ===================
	fmt.Println("\n=== Closures ===")

	// Counter closure
	counter := createCounter()
	fmt.Printf("counter(): %d\n", counter())
	fmt.Printf("counter(): %d\n", counter())
	fmt.Printf("counter(): %d\n", counter())

	// Multiplier factory
	double := multiplier(2)
	triple := multiplier(3)
	fmt.Printf("double(5) = %d\n", double(5))
	fmt.Printf("triple(5) = %d\n", triple(5))

	// ===================
	// Higher-Order Functions
	// ===================
	fmt.Println("\n=== Higher-Order Functions ===")

	nums := []int{1, 2, 3, 4, 5}

	// Map
	squared := mapInts(nums, func(n int) int { return n * n })
	fmt.Printf("map(square): %v\n", squared)

	// Filter
	evens := filterInts(nums, func(n int) bool { return n%2 == 0 })
	fmt.Printf("filter(even): %v\n", evens)

	// Reduce
	total := reduceInts(nums, 0, func(acc, n int) int { return acc + n })
	fmt.Printf("reduce(sum): %d\n", total)

	// ===================
	// Defer
	// ===================
	fmt.Println("\n=== Defer ===")
	deferExample()

	// ===================
	// Recursion
	// ===================
	fmt.Println("\n=== Recursion ===")
	fmt.Printf("factorial(5) = %d\n", factorial(5))
	fmt.Printf("fibonacci(10) = %d\n", fibonacci(10))

	// ===================
	// Method (function with receiver)
	// ===================
	fmt.Println("\n=== Methods ===")
	rect := Rectangle{Width: 10, Height: 5}
	fmt.Printf("Rectangle: %+v\n", rect)
	fmt.Printf("Area: %d\n", rect.Area())
	fmt.Printf("Perimeter: %d\n", rect.Perimeter())

	rect.Scale(2)
	fmt.Printf("After Scale(2): %+v\n", rect)
}

// Basic function with parameters and return value
func add(a, b int) int {
	return a + b
}

// Function with no return value
func greet(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// Multiple return values
func calculate(a, b int) (int, int) {
	return a + b, a * b
}

// Named return values
func divide(dividend, divisor int) (quotient, remainder int) {
	quotient = dividend / divisor
	remainder = dividend % divisor
	return // naked return uses named values
}

// Error handling pattern
func safeDivide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Variadic function (accepts any number of arguments)
func sumAll(numbers ...int) int {
	total := 0
	for _, n := range numbers {
		total += n
	}
	return total
}

// Function that multiplies two numbers
func multiply(a, b int) int {
	return a * b
}

// Higher-order function: takes a function as parameter
func applyOperation(a, b int, op func(int, int) int) int {
	return op(a, b)
}

// Closure: returns a function that captures external state
func createCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Factory function using closure
func multiplier(factor int) func(int) int {
	return func(n int) int {
		return n * factor
	}
}

// Map function for int slices
func mapInts(nums []int, fn func(int) int) []int {
	result := make([]int, len(nums))
	for i, n := range nums {
		result[i] = fn(n)
	}
	return result
}

// Filter function for int slices
func filterInts(nums []int, fn func(int) bool) []int {
	result := []int{}
	for _, n := range nums {
		if fn(n) {
			result = append(result, n)
		}
	}
	return result
}

// Reduce function for int slices
func reduceInts(nums []int, initial int, fn func(int, int) int) int {
	result := initial
	for _, n := range nums {
		result = fn(result, n)
	}
	return result
}

// Demonstrate defer
func deferExample() {
	defer fmt.Println("3. Third (deferred first)")
	defer fmt.Println("2. Second (deferred second)")
	fmt.Println("1. First (not deferred)")
	// Deferred calls execute in LIFO order
}

// Recursive function: factorial
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

// Recursive function: fibonacci
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

// Rectangle type for method examples
type Rectangle struct {
	Width  int
	Height int
}

// Method with value receiver
func (r Rectangle) Area() int {
	return r.Width * r.Height
}

// Method with value receiver
func (r Rectangle) Perimeter() int {
	return 2 * (r.Width + r.Height)
}

// Method with pointer receiver (can modify the receiver)
func (r *Rectangle) Scale(factor int) {
	r.Width *= factor
	r.Height *= factor
}

// JoinStrings joins strings with a separator
func JoinStrings(sep string, strs ...string) string {
	return strings.Join(strs, sep)
}
