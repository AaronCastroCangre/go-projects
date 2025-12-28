// Package main demonstrates Go arrays and slices
package main

import (
	"fmt"
	"sort"
)

func main() {
	// ===================
	// Arrays
	// ===================
	fmt.Println("=== Arrays ===")

	// Array declaration (fixed size)
	var arr1 [5]int                        // Zero-valued array
	arr2 := [5]int{1, 2, 3, 4, 5}          // With values
	arr3 := [...]int{10, 20, 30}           // Size inferred from values
	arr4 := [5]int{0: 1, 4: 5}             // Sparse initialization

	fmt.Printf("arr1: %v (zero-valued)\n", arr1)
	fmt.Printf("arr2: %v\n", arr2)
	fmt.Printf("arr3: %v (size inferred: %d)\n", arr3, len(arr3))
	fmt.Printf("arr4: %v (sparse init)\n", arr4)

	// Array access and modification
	arr2[0] = 100
	fmt.Printf("arr2 after modification: %v\n", arr2)
	fmt.Printf("arr2[0]: %d, arr2[4]: %d\n", arr2[0], arr2[4])

	// Array iteration
	fmt.Print("Iterating arr2: ")
	for i, v := range arr2 {
		fmt.Printf("[%d]=%d ", i, v)
	}
	fmt.Println()

	// Arrays are values (copied on assignment)
	arrCopy := arr2
	arrCopy[0] = 999
	fmt.Printf("Original arr2[0]: %d, Copy[0]: %d\n", arr2[0], arrCopy[0])

	// Multi-dimensional arrays
	var matrix [3][3]int
	matrix[0][0] = 1
	matrix[1][1] = 2
	matrix[2][2] = 3
	fmt.Printf("Matrix: %v\n", matrix)

	// ===================
	// Slices
	// ===================
	fmt.Println("\n=== Slices ===")

	// Slice creation
	var slice1 []int                          // nil slice
	slice2 := []int{1, 2, 3, 4, 5}            // Literal
	slice3 := make([]int, 5)                   // make with length
	slice4 := make([]int, 3, 10)               // make with length and capacity

	fmt.Printf("slice1: %v, nil: %t, len: %d\n", slice1, slice1 == nil, len(slice1))
	fmt.Printf("slice2: %v, len: %d, cap: %d\n", slice2, len(slice2), cap(slice2))
	fmt.Printf("slice3: %v, len: %d, cap: %d\n", slice3, len(slice3), cap(slice3))
	fmt.Printf("slice4: %v, len: %d, cap: %d\n", slice4, len(slice4), cap(slice4))

	// Slice from array
	arr := [5]int{10, 20, 30, 40, 50}
	sliceFromArr := arr[1:4] // Elements 1, 2, 3 (not 4)
	fmt.Printf("Array: %v, Slice[1:4]: %v\n", arr, sliceFromArr)

	// Slice operations
	fmt.Println("\n=== Slice Operations ===")

	s := []int{1, 2, 3}

	// Append
	s = append(s, 4)
	fmt.Printf("After append(s, 4): %v\n", s)

	s = append(s, 5, 6, 7)
	fmt.Printf("After append(s, 5, 6, 7): %v\n", s)

	// Append another slice
	other := []int{8, 9, 10}
	s = append(s, other...)
	fmt.Printf("After append(s, other...): %v\n", s)

	// Slicing
	fmt.Println("\n=== Slicing ===")
	nums := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	fmt.Printf("nums: %v\n", nums)
	fmt.Printf("nums[2:5]: %v\n", nums[2:5])   // Elements 2, 3, 4
	fmt.Printf("nums[:5]: %v\n", nums[:5])     // First 5 elements
	fmt.Printf("nums[5:]: %v\n", nums[5:])     // From index 5 to end
	fmt.Printf("nums[:]: %v\n", nums[:])       // All elements (copy reference)

	// Full slice expression (controls capacity)
	fullSlice := nums[2:5:7] // [low:high:max] - cap = max - low
	fmt.Printf("nums[2:5:7]: %v, len: %d, cap: %d\n", fullSlice, len(fullSlice), cap(fullSlice))

	// Copy
	fmt.Println("\n=== Copy ===")
	src := []int{1, 2, 3, 4, 5}
	dst := make([]int, len(src))
	copied := copy(dst, src)
	fmt.Printf("Source: %v\n", src)
	fmt.Printf("Destination: %v (copied %d elements)\n", dst, copied)

	// Modifying dst doesn't affect src
	dst[0] = 100
	fmt.Printf("After dst[0] = 100: src[0] = %d\n", src[0])

	// ===================
	// Common Slice Patterns
	// ===================
	fmt.Println("\n=== Common Patterns ===")

	// Filter
	original := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := Filter(original, func(n int) bool { return n%2 == 0 })
	fmt.Printf("Filter evens: %v\n", evens)

	// Remove element
	toRemove := []int{1, 2, 3, 4, 5}
	toRemove = RemoveAt(toRemove, 2)
	fmt.Printf("After removing index 2: %v\n", toRemove)

	// Insert element
	toInsert := []int{1, 2, 4, 5}
	toInsert = InsertAt(toInsert, 2, 3)
	fmt.Printf("After inserting 3 at index 2: %v\n", toInsert)

	// Reverse
	toReverse := []int{1, 2, 3, 4, 5}
	Reverse(toReverse)
	fmt.Printf("Reversed: %v\n", toReverse)

	// Contains
	sample := []int{1, 2, 3, 4, 5}
	fmt.Printf("Contains(sample, 3): %t\n", Contains(sample, 3))
	fmt.Printf("Contains(sample, 10): %t\n", Contains(sample, 10))

	// ===================
	// Slice Gotchas
	// ===================
	fmt.Println("\n=== Slice Gotchas ===")

	// Slices share underlying array
	original2 := []int{1, 2, 3, 4, 5}
	subSlice := original2[1:4]
	subSlice[0] = 999
	fmt.Printf("Original after modifying subSlice: %v\n", original2)

	// Appending may create new array
	small := make([]int, 2, 2)
	small[0], small[1] = 1, 2
	fmt.Printf("Before append: %v, cap: %d\n", small, cap(small))

	big := append(small, 3)
	fmt.Printf("After append: %v, cap: %d\n", big, cap(big))

	small[0] = 999
	fmt.Printf("small[0] = 999: small=%v, big=%v (separate arrays now)\n", small, big)

	// ===================
	// Sorting
	// ===================
	fmt.Println("\n=== Sorting ===")

	unsorted := []int{5, 2, 8, 1, 9, 3}
	sort.Ints(unsorted)
	fmt.Printf("Sorted ints: %v\n", unsorted)

	strings := []string{"banana", "apple", "cherry"}
	sort.Strings(strings)
	fmt.Printf("Sorted strings: %v\n", strings)

	// Check if sorted
	fmt.Printf("Is sorted: %t\n", sort.IntsAreSorted(unsorted))
}

// Filter returns a new slice with elements that satisfy the predicate
func Filter(slice []int, predicate func(int) bool) []int {
	result := []int{}
	for _, v := range slice {
		if predicate(v) {
			result = append(result, v)
		}
	}
	return result
}

// RemoveAt removes element at index
func RemoveAt(slice []int, index int) []int {
	if index < 0 || index >= len(slice) {
		return slice
	}
	return append(slice[:index], slice[index+1:]...)
}

// InsertAt inserts value at index
func InsertAt(slice []int, index int, value int) []int {
	if index < 0 || index > len(slice) {
		return slice
	}
	slice = append(slice[:index], append([]int{value}, slice[index:]...)...)
	return slice
}

// Reverse reverses a slice in place
func Reverse(slice []int) {
	for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
		slice[i], slice[j] = slice[j], slice[i]
	}
}

// Contains checks if slice contains value
func Contains(slice []int, value int) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

// Sum returns sum of all elements
func Sum(slice []int) int {
	total := 0
	for _, v := range slice {
		total += v
	}
	return total
}

// Max returns maximum element
func Max(slice []int) (int, bool) {
	if len(slice) == 0 {
		return 0, false
	}
	max := slice[0]
	for _, v := range slice[1:] {
		if v > max {
			max = v
		}
	}
	return max, true
}

// Unique returns slice with duplicates removed
func Unique(slice []int) []int {
	seen := make(map[int]bool)
	result := []int{}
	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
