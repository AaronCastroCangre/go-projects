// Package main demonstrates the Iterator pattern
// Iterator provides sequential access to elements without exposing structure
package main

import (
	"fmt"
)

// ===================
// Iterator Interface
// ===================

// Iterator interface for traversing collections
type Iterator[T any] interface {
	HasNext() bool
	Next() T
	Reset()
}

// ===================
// Collection Interface
// ===================

// Collection interface that creates iterators
type Collection[T any] interface {
	CreateIterator() Iterator[T]
}

// ===================
// Slice Iterator
// ===================

// SliceIterator iterates over a slice
type SliceIterator[T any] struct {
	items []T
	index int
}

func NewSliceIterator[T any](items []T) *SliceIterator[T] {
	return &SliceIterator[T]{items: items, index: 0}
}

func (s *SliceIterator[T]) HasNext() bool {
	return s.index < len(s.items)
}

func (s *SliceIterator[T]) Next() T {
	item := s.items[s.index]
	s.index++
	return item
}

func (s *SliceIterator[T]) Reset() {
	s.index = 0
}

// ===================
// Reverse Iterator
// ===================

// ReverseIterator iterates in reverse order
type ReverseIterator[T any] struct {
	items []T
	index int
}

func NewReverseIterator[T any](items []T) *ReverseIterator[T] {
	return &ReverseIterator[T]{items: items, index: len(items) - 1}
}

func (r *ReverseIterator[T]) HasNext() bool {
	return r.index >= 0
}

func (r *ReverseIterator[T]) Next() T {
	item := r.items[r.index]
	r.index--
	return item
}

func (r *ReverseIterator[T]) Reset() {
	r.index = len(r.items) - 1
}

// ===================
// Book Collection Example
// ===================

// Book represents a book
type Book struct {
	Title  string
	Author string
	Year   int
}

// BookCollection holds books
type BookCollection struct {
	books []Book
}

func NewBookCollection() *BookCollection {
	return &BookCollection{books: []Book{}}
}

func (c *BookCollection) Add(book Book) {
	c.books = append(c.books, book)
}

func (c *BookCollection) CreateIterator() Iterator[Book] {
	return NewSliceIterator(c.books)
}

func (c *BookCollection) CreateReverseIterator() Iterator[Book] {
	return NewReverseIterator(c.books)
}

func (c *BookCollection) Len() int {
	return len(c.books)
}

// ===================
// Filtered Iterator
// ===================

// FilterIterator filters elements based on a predicate
type FilterIterator[T any] struct {
	inner     Iterator[T]
	predicate func(T) bool
	current   T
	hasItem   bool
}

func NewFilterIterator[T any](inner Iterator[T], predicate func(T) bool) *FilterIterator[T] {
	f := &FilterIterator[T]{inner: inner, predicate: predicate}
	f.advance()
	return f
}

func (f *FilterIterator[T]) advance() {
	f.hasItem = false
	for f.inner.HasNext() {
		item := f.inner.Next()
		if f.predicate(item) {
			f.current = item
			f.hasItem = true
			return
		}
	}
}

func (f *FilterIterator[T]) HasNext() bool {
	return f.hasItem
}

func (f *FilterIterator[T]) Next() T {
	item := f.current
	f.advance()
	return item
}

func (f *FilterIterator[T]) Reset() {
	f.inner.Reset()
	f.advance()
}

// ===================
// Binary Tree Iterator
// ===================

// TreeNode represents a binary tree node
type TreeNode struct {
	Value int
	Left  *TreeNode
	Right *TreeNode
}

// InOrderIterator traverses tree in-order
type InOrderIterator struct {
	stack   []*TreeNode
	current *TreeNode
}

func NewInOrderIterator(root *TreeNode) *InOrderIterator {
	it := &InOrderIterator{stack: []*TreeNode{}, current: root}
	it.pushLeft(root)
	return it
}

func (i *InOrderIterator) pushLeft(node *TreeNode) {
	for node != nil {
		i.stack = append(i.stack, node)
		node = node.Left
	}
}

func (i *InOrderIterator) HasNext() bool {
	return len(i.stack) > 0
}

func (i *InOrderIterator) Next() int {
	// Pop from stack
	node := i.stack[len(i.stack)-1]
	i.stack = i.stack[:len(i.stack)-1]

	// Push left subtree of right child
	i.pushLeft(node.Right)

	return node.Value
}

func (i *InOrderIterator) Reset() {
	i.stack = []*TreeNode{}
	i.pushLeft(i.current)
}

// PreOrderIterator traverses tree pre-order
type PreOrderIterator struct {
	stack []*TreeNode
	root  *TreeNode
}

func NewPreOrderIterator(root *TreeNode) *PreOrderIterator {
	it := &PreOrderIterator{stack: []*TreeNode{}, root: root}
	if root != nil {
		it.stack = append(it.stack, root)
	}
	return it
}

func (p *PreOrderIterator) HasNext() bool {
	return len(p.stack) > 0
}

func (p *PreOrderIterator) Next() int {
	// Pop from stack
	node := p.stack[len(p.stack)-1]
	p.stack = p.stack[:len(p.stack)-1]

	// Push right first, then left (so left is processed first)
	if node.Right != nil {
		p.stack = append(p.stack, node.Right)
	}
	if node.Left != nil {
		p.stack = append(p.stack, node.Left)
	}

	return node.Value
}

func (p *PreOrderIterator) Reset() {
	p.stack = []*TreeNode{}
	if p.root != nil {
		p.stack = append(p.stack, p.root)
	}
}

// ===================
// Range Iterator
// ===================

// RangeIterator iterates over a numeric range
type RangeIterator struct {
	start   int
	end     int
	step    int
	current int
}

func NewRangeIterator(start, end, step int) *RangeIterator {
	return &RangeIterator{
		start:   start,
		end:     end,
		step:    step,
		current: start,
	}
}

func (r *RangeIterator) HasNext() bool {
	if r.step > 0 {
		return r.current < r.end
	}
	return r.current > r.end
}

func (r *RangeIterator) Next() int {
	value := r.current
	r.current += r.step
	return value
}

func (r *RangeIterator) Reset() {
	r.current = r.start
}

// ===================
// Channel Iterator
// ===================

// ChannelIterator iterates over channel values
type ChannelIterator[T any] struct {
	ch      <-chan T
	current T
	hasNext bool
}

func NewChannelIterator[T any](ch <-chan T) *ChannelIterator[T] {
	it := &ChannelIterator[T]{ch: ch}
	it.advance()
	return it
}

func (c *ChannelIterator[T]) advance() {
	var ok bool
	c.current, ok = <-c.ch
	c.hasNext = ok
}

func (c *ChannelIterator[T]) HasNext() bool {
	return c.hasNext
}

func (c *ChannelIterator[T]) Next() T {
	value := c.current
	c.advance()
	return value
}

func (c *ChannelIterator[T]) Reset() {
	// Cannot reset channel iterator
}

// ===================
// Map Iterator
// ===================

// MapEntry represents a key-value pair
type MapEntry[K comparable, V any] struct {
	Key   K
	Value V
}

// MapIterator iterates over map entries
type MapIterator[K comparable, V any] struct {
	entries []MapEntry[K, V]
	index   int
}

func NewMapIterator[K comparable, V any](m map[K]V) *MapIterator[K, V] {
	entries := make([]MapEntry[K, V], 0, len(m))
	for k, v := range m {
		entries = append(entries, MapEntry[K, V]{Key: k, Value: v})
	}
	return &MapIterator[K, V]{entries: entries, index: 0}
}

func (m *MapIterator[K, V]) HasNext() bool {
	return m.index < len(m.entries)
}

func (m *MapIterator[K, V]) Next() MapEntry[K, V] {
	entry := m.entries[m.index]
	m.index++
	return entry
}

func (m *MapIterator[K, V]) Reset() {
	m.index = 0
}

func main() {
	fmt.Println("=== Iterator Pattern ===")
	fmt.Println("Sequential access without exposing structure")
	fmt.Println()

	// ===================
	// Book Collection
	// ===================
	fmt.Println("=== Book Collection ===")

	books := NewBookCollection()
	books.Add(Book{Title: "Design Patterns", Author: "GoF", Year: 1994})
	books.Add(Book{Title: "Clean Code", Author: "Robert Martin", Year: 2008})
	books.Add(Book{Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015})

	fmt.Println("Forward iteration:")
	iter := books.CreateIterator()
	for iter.HasNext() {
		book := iter.Next()
		fmt.Printf("  - %s by %s (%d)\n", book.Title, book.Author, book.Year)
	}

	fmt.Println("\nReverse iteration:")
	revIter := books.CreateReverseIterator()
	for revIter.HasNext() {
		book := revIter.Next()
		fmt.Printf("  - %s by %s (%d)\n", book.Title, book.Author, book.Year)
	}

	// ===================
	// Filtered Iterator
	// ===================
	fmt.Println("\n=== Filtered Iterator ===")

	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	baseIter := NewSliceIterator(numbers)
	evenFilter := NewFilterIterator(baseIter, func(n int) bool {
		return n%2 == 0
	})

	fmt.Print("Even numbers: ")
	for evenFilter.HasNext() {
		fmt.Printf("%d ", evenFilter.Next())
	}
	fmt.Println()

	// ===================
	// Binary Tree Iterator
	// ===================
	fmt.Println("\n=== Binary Tree Iterator ===")

	//       4
	//      / \
	//     2   6
	//    / \ / \
	//   1  3 5  7
	root := &TreeNode{
		Value: 4,
		Left: &TreeNode{
			Value: 2,
			Left:  &TreeNode{Value: 1},
			Right: &TreeNode{Value: 3},
		},
		Right: &TreeNode{
			Value: 6,
			Left:  &TreeNode{Value: 5},
			Right: &TreeNode{Value: 7},
		},
	}

	fmt.Print("In-order traversal: ")
	inOrder := NewInOrderIterator(root)
	for inOrder.HasNext() {
		fmt.Printf("%d ", inOrder.Next())
	}
	fmt.Println()

	fmt.Print("Pre-order traversal: ")
	preOrder := NewPreOrderIterator(root)
	for preOrder.HasNext() {
		fmt.Printf("%d ", preOrder.Next())
	}
	fmt.Println()

	// ===================
	// Range Iterator
	// ===================
	fmt.Println("\n=== Range Iterator ===")

	fmt.Print("Range 0 to 10 by 2: ")
	rangeIter := NewRangeIterator(0, 10, 2)
	for rangeIter.HasNext() {
		fmt.Printf("%d ", rangeIter.Next())
	}
	fmt.Println()

	fmt.Print("Countdown 10 to 0: ")
	countdownIter := NewRangeIterator(10, 0, -1)
	for countdownIter.HasNext() {
		fmt.Printf("%d ", countdownIter.Next())
	}
	fmt.Println()

	// ===================
	// Channel Iterator
	// ===================
	fmt.Println("\n=== Channel Iterator ===")

	ch := make(chan int)
	go func() {
		for i := 1; i <= 5; i++ {
			ch <- i * 10
		}
		close(ch)
	}()

	fmt.Print("Channel values: ")
	chIter := NewChannelIterator(ch)
	for chIter.HasNext() {
		fmt.Printf("%d ", chIter.Next())
	}
	fmt.Println()

	// ===================
	// Map Iterator
	// ===================
	fmt.Println("\n=== Map Iterator ===")

	ages := map[string]int{
		"Alice": 30,
		"Bob":   25,
		"Carol": 35,
	}

	fmt.Println("Map entries:")
	mapIter := NewMapIterator(ages)
	for mapIter.HasNext() {
		entry := mapIter.Next()
		fmt.Printf("  %s: %d years old\n", entry.Key, entry.Value)
	}
}
