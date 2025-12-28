// Package main demonstrates Go generics (Go 1.18+)
package main

import (
	"cmp"
	"fmt"
	"slices"
)

func main() {
	// ===================
	// Generic Functions
	// ===================
	fmt.Println("=== Generic Functions ===")

	// Works with any type
	intMin := Min(3, 5)
	floatMin := Min(3.14, 2.71)
	strMin := Min("apple", "banana")

	fmt.Printf("Min(3, 5) = %d\n", intMin)
	fmt.Printf("Min(3.14, 2.71) = %f\n", floatMin)
	fmt.Printf("Min(\"apple\", \"banana\") = %s\n", strMin)

	// ===================
	// Generic Constraints
	// ===================
	fmt.Println("\n=== Generic Constraints ===")

	nums := []int{5, 2, 8, 1, 9, 3}
	sum := Sum(nums)
	fmt.Printf("Sum(%v) = %d\n", nums, sum)

	floats := []float64{1.1, 2.2, 3.3}
	sumFloats := Sum(floats)
	fmt.Printf("Sum(%v) = %.1f\n", floats, sumFloats)

	// ===================
	// Generic Types
	// ===================
	fmt.Println("\n=== Generic Types ===")

	// Stack of ints
	intStack := &Stack[int]{}
	intStack.Push(1)
	intStack.Push(2)
	intStack.Push(3)
	fmt.Printf("Int Stack: %v\n", intStack.items)
	fmt.Printf("Pop: %d\n", intStack.Pop())

	// Stack of strings
	strStack := &Stack[string]{}
	strStack.Push("hello")
	strStack.Push("world")
	fmt.Printf("String Stack: %v\n", strStack.items)

	// ===================
	// Generic Pair
	// ===================
	fmt.Println("\n=== Generic Pair ===")

	pair := NewPair("name", 42)
	fmt.Printf("Pair: %v\n", pair)
	fmt.Printf("First: %s, Second: %d\n", pair.First, pair.Second)

	// Swap
	swapped := pair.Swap()
	fmt.Printf("Swapped: First=%d, Second=%s\n", swapped.First, swapped.Second)

	// ===================
	// Generic Map/Filter/Reduce
	// ===================
	fmt.Println("\n=== Map/Filter/Reduce ===")

	numbers := []int{1, 2, 3, 4, 5}

	// Map
	doubled := Map(numbers, func(n int) int { return n * 2 })
	fmt.Printf("Map(double): %v\n", doubled)

	// Filter
	evens := Filter(numbers, func(n int) bool { return n%2 == 0 })
	fmt.Printf("Filter(even): %v\n", evens)

	// Reduce
	total := Reduce(numbers, 0, func(acc, n int) int { return acc + n })
	fmt.Printf("Reduce(sum): %d\n", total)

	// ===================
	// Generic Optional/Result
	// ===================
	fmt.Println("\n=== Generic Optional ===")

	opt1 := Some(42)
	opt2 := None[int]()

	fmt.Printf("opt1: %v, HasValue: %t\n", opt1, opt1.HasValue())
	fmt.Printf("opt2: %v, HasValue: %t\n", opt2, opt2.HasValue())
	fmt.Printf("opt1.GetOrDefault(0): %d\n", opt1.GetOrDefault(0))
	fmt.Printf("opt2.GetOrDefault(0): %d\n", opt2.GetOrDefault(0))

	// ===================
	// Generic Cache
	// ===================
	fmt.Println("\n=== Generic Cache ===")

	cache := NewCache[string, int]()
	cache.Set("one", 1)
	cache.Set("two", 2)

	if val, ok := cache.Get("one"); ok {
		fmt.Printf("cache[\"one\"] = %d\n", val)
	}

	// ===================
	// Multiple Type Parameters
	// ===================
	fmt.Println("\n=== Multiple Type Parameters ===")

	m := map[string]int{"a": 1, "b": 2, "c": 3}
	keys := Keys(m)
	values := Values(m)

	fmt.Printf("Keys: %v\n", keys)
	fmt.Printf("Values: %v\n", values)

	// ===================
	// Type Constraints Interface
	// ===================
	fmt.Println("\n=== Custom Constraints ===")

	// Using built-in cmp.Ordered
	sortedInts := SortSlice([]int{3, 1, 4, 1, 5, 9})
	fmt.Printf("Sorted ints: %v\n", sortedInts)

	sortedStrs := SortSlice([]string{"banana", "apple", "cherry"})
	fmt.Printf("Sorted strings: %v\n", sortedStrs)

	// ===================
	// Generic Linked List
	// ===================
	fmt.Println("\n=== Generic Linked List ===")

	list := &LinkedList[int]{}
	list.Append(1)
	list.Append(2)
	list.Append(3)

	fmt.Printf("List: %v\n", list.ToSlice())
	fmt.Printf("Length: %d\n", list.Length())

	// ===================
	// Type Sets
	// ===================
	fmt.Println("\n=== Type Sets ===")

	fmt.Printf("Stringify(42): %s\n", Stringify(42))
	fmt.Printf("Stringify(3.14): %s\n", Stringify(3.14))
	fmt.Printf("Stringify(\"hello\"): %s\n", Stringify("hello"))
}

// ===================
// Basic Generic Function
// ===================

// Min returns the minimum of two values
func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// Max returns the maximum of two values
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// ===================
// Numeric Constraint
// ===================

// Number represents all numeric types
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Sum adds all numbers in a slice
func Sum[T Number](nums []T) T {
	var sum T
	for _, n := range nums {
		sum += n
	}
	return sum
}

// Average calculates the average
func Average[T Number](nums []T) float64 {
	if len(nums) == 0 {
		return 0
	}
	var sum T
	for _, n := range nums {
		sum += n
	}
	return float64(sum) / float64(len(nums))
}

// ===================
// Generic Stack
// ===================

// Stack is a generic stack implementation
type Stack[T any] struct {
	items []T
}

// Push adds an item to the stack
func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop removes and returns the top item
func (s *Stack[T]) Pop() T {
	if len(s.items) == 0 {
		var zero T
		return zero
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item
}

// Peek returns the top item without removing it
func (s *Stack[T]) Peek() T {
	if len(s.items) == 0 {
		var zero T
		return zero
	}
	return s.items[len(s.items)-1]
}

// IsEmpty returns true if stack is empty
func (s *Stack[T]) IsEmpty() bool {
	return len(s.items) == 0
}

// Size returns the number of items
func (s *Stack[T]) Size() int {
	return len(s.items)
}

// ===================
// Generic Pair
// ===================

// Pair holds two values of potentially different types
type Pair[T, U any] struct {
	First  T
	Second U
}

// NewPair creates a new pair
func NewPair[T, U any](first T, second U) Pair[T, U] {
	return Pair[T, U]{First: first, Second: second}
}

// Swap returns a new pair with swapped values
func (p Pair[T, U]) Swap() Pair[U, T] {
	return Pair[U, T]{First: p.Second, Second: p.First}
}

// ===================
// Functional Operations
// ===================

// Map transforms a slice using a function
func Map[T, U any](slice []T, fn func(T) U) []U {
	result := make([]U, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Filter returns elements that satisfy the predicate
func Filter[T any](slice []T, fn func(T) bool) []T {
	var result []T
	for _, v := range slice {
		if fn(v) {
			result = append(result, v)
		}
	}
	return result
}

// Reduce reduces a slice to a single value
func Reduce[T, U any](slice []T, initial U, fn func(U, T) U) U {
	result := initial
	for _, v := range slice {
		result = fn(result, v)
	}
	return result
}

// ===================
// Generic Optional
// ===================

// Optional represents a value that may or may not exist
type Optional[T any] struct {
	value    T
	hasValue bool
}

// Some creates an Optional with a value
func Some[T any](value T) Optional[T] {
	return Optional[T]{value: value, hasValue: true}
}

// None creates an empty Optional
func None[T any]() Optional[T] {
	return Optional[T]{}
}

// HasValue returns true if value exists
func (o Optional[T]) HasValue() bool {
	return o.hasValue
}

// Get returns the value (may panic if empty)
func (o Optional[T]) Get() T {
	if !o.hasValue {
		panic("Optional is empty")
	}
	return o.value
}

// GetOrDefault returns the value or a default
func (o Optional[T]) GetOrDefault(defaultValue T) T {
	if !o.hasValue {
		return defaultValue
	}
	return o.value
}

// ===================
// Generic Cache
// ===================

// Cache is a simple generic cache
type Cache[K comparable, V any] struct {
	items map[K]V
}

// NewCache creates a new cache
func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{items: make(map[K]V)}
}

// Set adds or updates a value
func (c *Cache[K, V]) Set(key K, value V) {
	c.items[key] = value
}

// Get retrieves a value
func (c *Cache[K, V]) Get(key K) (V, bool) {
	value, ok := c.items[key]
	return value, ok
}

// Delete removes a value
func (c *Cache[K, V]) Delete(key K) {
	delete(c.items, key)
}

// ===================
// Map Utilities
// ===================

// Keys returns all keys from a map
func Keys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// Values returns all values from a map
func Values[K comparable, V any](m map[K]V) []V {
	values := make([]V, 0, len(m))
	for _, v := range m {
		values = append(values, v)
	}
	return values
}

// ===================
// Sorting
// ===================

// SortSlice sorts a slice of ordered elements
func SortSlice[T cmp.Ordered](s []T) []T {
	result := make([]T, len(s))
	copy(result, s)
	slices.Sort(result)
	return result
}

// ===================
// Generic Linked List
// ===================

// Node represents a linked list node
type Node[T any] struct {
	Value T
	Next  *Node[T]
}

// LinkedList is a generic linked list
type LinkedList[T any] struct {
	head *Node[T]
	tail *Node[T]
	size int
}

// Append adds a value to the end
func (l *LinkedList[T]) Append(value T) {
	node := &Node[T]{Value: value}
	if l.tail == nil {
		l.head = node
		l.tail = node
	} else {
		l.tail.Next = node
		l.tail = node
	}
	l.size++
}

// Length returns the number of elements
func (l *LinkedList[T]) Length() int {
	return l.size
}

// ToSlice converts to a slice
func (l *LinkedList[T]) ToSlice() []T {
	result := make([]T, 0, l.size)
	current := l.head
	for current != nil {
		result = append(result, current.Value)
		current = current.Next
	}
	return result
}

// ===================
// Stringable Constraint
// ===================

// Stringable types can be converted to string
type Stringable interface {
	~int | ~int64 | ~float64 | ~string | ~bool
}

// Stringify converts a value to string
func Stringify[T Stringable](v T) string {
	return fmt.Sprintf("%v", v)
}

// Contains checks if slice contains value
func Contains[T comparable](slice []T, value T) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

// Unique returns slice with duplicates removed
func Unique[T comparable](slice []T) []T {
	seen := make(map[T]bool)
	var result []T
	for _, v := range slice {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}
