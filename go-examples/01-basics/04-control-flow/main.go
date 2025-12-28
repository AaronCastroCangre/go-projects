// Package main demonstrates Go control flow statements
package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// ===================
	// If/Else Statements
	// ===================
	fmt.Println("=== If/Else Statements ===")

	age := 18
	if age >= 18 {
		fmt.Println("You are an adult")
	} else {
		fmt.Println("You are a minor")
	}

	// If with initialization statement
	if score := 85; score >= 90 {
		fmt.Println("Grade: A")
	} else if score >= 80 {
		fmt.Println("Grade: B")
	} else if score >= 70 {
		fmt.Println("Grade: C")
	} else {
		fmt.Println("Grade: F")
	}

	// ===================
	// Switch Statements
	// ===================
	fmt.Println("\n=== Switch Statements ===")

	// Basic switch
	day := time.Now().Weekday()
	switch day {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend!")
	case time.Monday:
		fmt.Println("It's Monday...")
	default:
		fmt.Println("It's a weekday")
	}

	// Switch with no condition (like if-else chain)
	hour := time.Now().Hour()
	switch {
	case hour < 12:
		fmt.Println("Good morning!")
	case hour < 17:
		fmt.Println("Good afternoon!")
	default:
		fmt.Println("Good evening!")
	}

	// Switch with initialization
	switch os := "linux"; os {
	case "darwin":
		fmt.Println("macOS")
	case "linux":
		fmt.Println("Linux")
	default:
		fmt.Println("Unknown OS")
	}

	// Type switch
	printType(42)
	printType("hello")
	printType(3.14)
	printType(true)

	// Fallthrough
	fmt.Println("\n=== Fallthrough ===")
	num := 1
	switch num {
	case 1:
		fmt.Println("One")
		fallthrough
	case 2:
		fmt.Println("Two or following One")
		fallthrough
	case 3:
		fmt.Println("Three or following")
	default:
		fmt.Println("Default")
	}

	// ===================
	// For Loops
	// ===================
	fmt.Println("\n=== For Loops ===")

	// Traditional for loop
	fmt.Print("Traditional: ")
	for i := 0; i < 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// While-style loop
	fmt.Print("While-style: ")
	count := 0
	for count < 5 {
		fmt.Print(count, " ")
		count++
	}
	fmt.Println()

	// Infinite loop with break
	fmt.Print("Infinite with break: ")
	n := 0
	for {
		if n >= 5 {
			break
		}
		fmt.Print(n, " ")
		n++
	}
	fmt.Println()

	// Continue statement
	fmt.Print("Skip evens: ")
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Print(i, " ")
	}
	fmt.Println()

	// ===================
	// Range Loop
	// ===================
	fmt.Println("\n=== Range Loop ===")

	// Range over slice
	fruits := []string{"apple", "banana", "cherry"}
	fmt.Print("Slice: ")
	for index, fruit := range fruits {
		fmt.Printf("[%d]%s ", index, fruit)
	}
	fmt.Println()

	// Range over map
	ages := map[string]int{"Alice": 30, "Bob": 25, "Charlie": 35}
	fmt.Println("Map:")
	for name, age := range ages {
		fmt.Printf("  %s is %d years old\n", name, age)
	}

	// Range over string (iterates runes)
	fmt.Print("String runes: ")
	for i, r := range "Go语言" {
		fmt.Printf("[%d]%c ", i, r)
	}
	fmt.Println()

	// Range with blank identifier
	fmt.Print("Values only: ")
	for _, fruit := range fruits {
		fmt.Print(fruit, " ")
	}
	fmt.Println()

	// Range for index only
	fmt.Print("Indices only: ")
	for i := range fruits {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// ===================
	// Labeled Statements
	// ===================
	fmt.Println("\n=== Labeled Statements ===")

	// Break with label
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				fmt.Println("Breaking outer loop")
				break outer
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
	}
	fmt.Println()

	// Continue with label
	fmt.Println("Continue with label:")
outerLoop:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue outerLoop
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
	}
	fmt.Println()

	// ===================
	// Goto Statement
	// ===================
	fmt.Println("\n=== Goto Statement (use sparingly) ===")
	i := 0
loop:
	if i < 3 {
		fmt.Printf("goto iteration: %d\n", i)
		i++
		goto loop
	}

	// ===================
	// Practical Examples
	// ===================
	fmt.Println("\n=== Practical Examples ===")

	fmt.Printf("FizzBuzz(15): %s\n", FizzBuzz(15))
	fmt.Printf("IsPrime(17): %t\n", IsPrime(17))
	fmt.Printf("GuessingGame simulation\n")
}

// printType demonstrates type switch
func printType(v interface{}) {
	switch t := v.(type) {
	case int:
		fmt.Printf("Integer: %d\n", t)
	case string:
		fmt.Printf("String: %s\n", t)
	case float64:
		fmt.Printf("Float64: %f\n", t)
	case bool:
		fmt.Printf("Boolean: %t\n", t)
	default:
		fmt.Printf("Unknown type: %T\n", t)
	}
}

// FizzBuzz returns FizzBuzz result for a number
func FizzBuzz(n int) string {
	switch {
	case n%15 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return fmt.Sprintf("%d", n)
	}
}

// IsPrime checks if a number is prime
func IsPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n <= 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	for i := 5; i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}

// Sum calculates sum of numbers from 1 to n
func Sum(n int) int {
	total := 0
	for i := 1; i <= n; i++ {
		total += i
	}
	return total
}

// CountVowels counts vowels in a string
func CountVowels(s string) int {
	count := 0
	for _, r := range s {
		switch r {
		case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
			count++
		}
	}
	return count
}

// GetGrade returns letter grade based on score
func GetGrade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}

// FindIndex finds index of element in slice, returns -1 if not found
func FindIndex(slice []int, target int) int {
	for i, v := range slice {
		if v == target {
			return i
		}
	}
	return -1
}

// GuessingGame simulates a number guessing game
func GuessingGame(target, maxAttempts int) int {
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		guess := rand.Intn(100) + 1
		if guess == target {
			return attempt
		}
	}
	return -1 // Failed to guess
}
