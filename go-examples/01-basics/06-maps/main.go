// Package main demonstrates Go maps
package main

import (
	"fmt"
	"sort"
	"sync"
)

func main() {
	// ===================
	// Map Creation
	// ===================
	fmt.Println("=== Map Creation ===")

	// Nil map (can read but not write!)
	var nilMap map[string]int
	fmt.Printf("Nil map: %v, is nil: %t\n", nilMap, nilMap == nil)

	// Make
	ages := make(map[string]int)
	ages["Alice"] = 30
	ages["Bob"] = 25
	fmt.Printf("ages: %v\n", ages)

	// Literal
	scores := map[string]int{
		"Alice":   95,
		"Bob":     87,
		"Charlie": 92,
	}
	fmt.Printf("scores: %v\n", scores)

	// Empty map literal (not nil)
	emptyMap := map[string]int{}
	fmt.Printf("Empty map: %v, is nil: %t\n", emptyMap, emptyMap == nil)

	// Map with capacity hint
	largeMap := make(map[string]int, 100)
	fmt.Printf("Large map len: %d\n", len(largeMap))

	// ===================
	// Map Operations
	// ===================
	fmt.Println("\n=== Map Operations ===")

	users := map[string]int{
		"Alice": 30,
		"Bob":   25,
	}

	// Read
	aliceAge := users["Alice"]
	fmt.Printf("Alice's age: %d\n", aliceAge)

	// Read non-existent key (returns zero value)
	unknownAge := users["Unknown"]
	fmt.Printf("Unknown's age (zero value): %d\n", unknownAge)

	// Check existence (comma ok idiom)
	age, exists := users["Alice"]
	if exists {
		fmt.Printf("Alice exists with age: %d\n", age)
	}

	_, exists = users["Unknown"]
	if !exists {
		fmt.Println("Unknown does not exist")
	}

	// Write
	users["Charlie"] = 35
	fmt.Printf("After adding Charlie: %v\n", users)

	// Update
	users["Alice"] = 31
	fmt.Printf("After updating Alice: %v\n", users)

	// Delete
	delete(users, "Bob")
	fmt.Printf("After deleting Bob: %v\n", users)

	// Delete non-existent key (no error)
	delete(users, "NonExistent")

	// Length
	fmt.Printf("Map length: %d\n", len(users))

	// ===================
	// Iteration
	// ===================
	fmt.Println("\n=== Iteration ===")

	colors := map[string]string{
		"red":   "#FF0000",
		"green": "#00FF00",
		"blue":  "#0000FF",
	}

	// Iterate (order is random!)
	fmt.Println("Random iteration:")
	for color, hex := range colors {
		fmt.Printf("  %s: %s\n", color, hex)
	}

	// Keys only
	fmt.Print("Keys: ")
	for key := range colors {
		fmt.Print(key, " ")
	}
	fmt.Println()

	// Sorted iteration
	fmt.Println("Sorted iteration:")
	keys := make([]string, 0, len(colors))
	for k := range colors {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("  %s: %s\n", k, colors[k])
	}

	// ===================
	// Complex Map Types
	// ===================
	fmt.Println("\n=== Complex Map Types ===")

	// Map of slices
	groups := map[string][]string{
		"fruits":     {"apple", "banana", "cherry"},
		"vegetables": {"carrot", "broccoli"},
	}
	fmt.Printf("groups: %v\n", groups)
	groups["fruits"] = append(groups["fruits"], "date")
	fmt.Printf("fruits after append: %v\n", groups["fruits"])

	// Nested maps
	users2 := map[string]map[string]string{
		"alice": {
			"email": "alice@example.com",
			"phone": "123-456-7890",
		},
		"bob": {
			"email": "bob@example.com",
			"phone": "098-765-4321",
		},
	}
	fmt.Printf("Alice's email: %s\n", users2["alice"]["email"])

	// Map with struct values
	type Person struct {
		Name string
		Age  int
	}
	people := map[string]Person{
		"p1": {Name: "Alice", Age: 30},
		"p2": {Name: "Bob", Age: 25},
	}
	fmt.Printf("people: %v\n", people)

	// Map with struct keys
	type Point struct {
		X, Y int
	}
	grid := map[Point]string{
		{0, 0}: "origin",
		{1, 0}: "right",
		{0, 1}: "up",
	}
	fmt.Printf("Point at (0,0): %s\n", grid[Point{0, 0}])

	// ===================
	// Map as Set
	// ===================
	fmt.Println("\n=== Map as Set ===")

	set := make(map[string]struct{}) // Empty struct uses 0 bytes
	set["apple"] = struct{}{}
	set["banana"] = struct{}{}
	set["apple"] = struct{}{} // Duplicate (no effect)

	fmt.Printf("Set: %v\n", set)
	fmt.Printf("Set size: %d\n", len(set))

	if _, exists := set["apple"]; exists {
		fmt.Println("apple is in the set")
	}

	if _, exists := set["cherry"]; !exists {
		fmt.Println("cherry is not in the set")
	}

	// ===================
	// Practical Examples
	// ===================
	fmt.Println("\n=== Practical Examples ===")

	// Word frequency
	text := "the quick brown fox jumps over the lazy dog the fox"
	freq := WordFrequency(text)
	fmt.Printf("Word frequency: %v\n", freq)

	// Group by
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	grouped := GroupBy(numbers, func(n int) string {
		if n%2 == 0 {
			return "even"
		}
		return "odd"
	})
	fmt.Printf("Grouped: %v\n", grouped)

	// Invert map
	original := map[string]int{"a": 1, "b": 2, "c": 3}
	inverted := InvertMap(original)
	fmt.Printf("Original: %v, Inverted: %v\n", original, inverted)

	// Merge maps
	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map[string]int{"b": 3, "c": 4}
	merged := MergeMaps(map1, map2)
	fmt.Printf("Merged: %v\n", merged)

	// ===================
	// Thread-Safe Map
	// ===================
	fmt.Println("\n=== Thread-Safe Map (sync.Map) ===")

	var safeMap sync.Map

	// Store
	safeMap.Store("key1", "value1")
	safeMap.Store("key2", "value2")

	// Load
	if val, ok := safeMap.Load("key1"); ok {
		fmt.Printf("key1: %v\n", val)
	}

	// LoadOrStore
	actual, loaded := safeMap.LoadOrStore("key3", "value3")
	fmt.Printf("key3: %v, was loaded: %t\n", actual, loaded)

	// Range
	fmt.Println("sync.Map contents:")
	safeMap.Range(func(key, value interface{}) bool {
		fmt.Printf("  %v: %v\n", key, value)
		return true // continue iteration
	})

	// Delete
	safeMap.Delete("key1")
}

// WordFrequency counts word occurrences
func WordFrequency(text string) map[string]int {
	freq := make(map[string]int)
	word := ""
	for _, r := range text + " " {
		if r == ' ' {
			if word != "" {
				freq[word]++
				word = ""
			}
		} else {
			word += string(r)
		}
	}
	return freq
}

// GroupBy groups slice elements by key function
func GroupBy(slice []int, keyFn func(int) string) map[string][]int {
	result := make(map[string][]int)
	for _, v := range slice {
		key := keyFn(v)
		result[key] = append(result[key], v)
	}
	return result
}

// InvertMap swaps keys and values
func InvertMap(m map[string]int) map[int]string {
	result := make(map[int]string)
	for k, v := range m {
		result[v] = k
	}
	return result
}

// MergeMaps merges multiple maps (later values override earlier)
func MergeMaps(maps ...map[string]int) map[string]int {
	result := make(map[string]int)
	for _, m := range maps {
		for k, v := range m {
			result[k] = v
		}
	}
	return result
}

// Keys returns all keys from a map
func Keys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Values returns all values from a map
func Values(m map[string]int) []int {
	values := make([]int, 0, len(m))
	for _, v := range m {
		values = append(values, v)
	}
	return values
}

// GetOrDefault returns value or default if key doesn't exist
func GetOrDefault(m map[string]int, key string, defaultVal int) int {
	if val, ok := m[key]; ok {
		return val
	}
	return defaultVal
}
