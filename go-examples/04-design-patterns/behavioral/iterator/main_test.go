package main

import (
	"testing"
)

func TestSliceIterator(t *testing.T) {
	items := []int{1, 2, 3, 4, 5}
	iter := NewSliceIterator(items)

	count := 0
	for iter.HasNext() {
		val := iter.Next()
		count++
		if val != count {
			t.Errorf("Expected %d, got %d", count, val)
		}
	}

	if count != 5 {
		t.Errorf("Expected 5 items, got %d", count)
	}
}

func TestSliceIteratorReset(t *testing.T) {
	items := []int{1, 2, 3}
	iter := NewSliceIterator(items)

	// Consume iterator
	for iter.HasNext() {
		iter.Next()
	}

	// Reset and iterate again
	iter.Reset()

	if !iter.HasNext() {
		t.Error("Iterator should have items after reset")
	}

	first := iter.Next()
	if first != 1 {
		t.Errorf("First item after reset = %d; want 1", first)
	}
}

func TestReverseIterator(t *testing.T) {
	items := []int{1, 2, 3, 4, 5}
	iter := NewReverseIterator(items)

	expected := []int{5, 4, 3, 2, 1}
	index := 0

	for iter.HasNext() {
		val := iter.Next()
		if val != expected[index] {
			t.Errorf("At index %d: expected %d, got %d", index, expected[index], val)
		}
		index++
	}
}

func TestReverseIteratorReset(t *testing.T) {
	items := []int{1, 2, 3}
	iter := NewReverseIterator(items)

	// Consume
	for iter.HasNext() {
		iter.Next()
	}

	iter.Reset()

	if !iter.HasNext() {
		t.Error("Iterator should have items after reset")
	}

	first := iter.Next()
	if first != 3 {
		t.Errorf("First item after reset = %d; want 3", first)
	}
}

func TestBookCollection(t *testing.T) {
	collection := NewBookCollection()
	collection.Add(Book{Title: "Book1", Author: "Author1", Year: 2020})
	collection.Add(Book{Title: "Book2", Author: "Author2", Year: 2021})

	if collection.Len() != 2 {
		t.Errorf("Len() = %d; want 2", collection.Len())
	}

	iter := collection.CreateIterator()
	count := 0
	for iter.HasNext() {
		iter.Next()
		count++
	}

	if count != 2 {
		t.Errorf("Iterated %d items; want 2", count)
	}
}

func TestBookCollectionReverseIterator(t *testing.T) {
	collection := NewBookCollection()
	collection.Add(Book{Title: "First", Author: "A", Year: 2020})
	collection.Add(Book{Title: "Second", Author: "B", Year: 2021})

	iter := collection.CreateReverseIterator()

	first := iter.Next()
	if first.Title != "Second" {
		t.Errorf("First reversed = %q; want 'Second'", first.Title)
	}
}

func TestFilterIterator(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	baseIter := NewSliceIterator(items)

	evenFilter := NewFilterIterator(baseIter, func(n int) bool {
		return n%2 == 0
	})

	expected := []int{2, 4, 6, 8, 10}
	index := 0

	for evenFilter.HasNext() {
		val := evenFilter.Next()
		if val != expected[index] {
			t.Errorf("At index %d: expected %d, got %d", index, expected[index], val)
		}
		index++
	}

	if index != 5 {
		t.Errorf("Expected 5 items, got %d", index)
	}
}

func TestFilterIteratorNoMatches(t *testing.T) {
	items := []int{1, 3, 5, 7}
	baseIter := NewSliceIterator(items)

	evenFilter := NewFilterIterator(baseIter, func(n int) bool {
		return n%2 == 0
	})

	if evenFilter.HasNext() {
		t.Error("Filter should have no matches")
	}
}

func TestInOrderIterator(t *testing.T) {
	root := &TreeNode{
		Value: 2,
		Left:  &TreeNode{Value: 1},
		Right: &TreeNode{Value: 3},
	}

	iter := NewInOrderIterator(root)
	expected := []int{1, 2, 3}
	index := 0

	for iter.HasNext() {
		val := iter.Next()
		if val != expected[index] {
			t.Errorf("At index %d: expected %d, got %d", index, expected[index], val)
		}
		index++
	}
}

func TestInOrderIteratorComplex(t *testing.T) {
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

	iter := NewInOrderIterator(root)
	expected := []int{1, 2, 3, 4, 5, 6, 7}
	index := 0

	for iter.HasNext() {
		val := iter.Next()
		if val != expected[index] {
			t.Errorf("At index %d: expected %d, got %d", index, expected[index], val)
		}
		index++
	}
}

func TestPreOrderIterator(t *testing.T) {
	root := &TreeNode{
		Value: 2,
		Left:  &TreeNode{Value: 1},
		Right: &TreeNode{Value: 3},
	}

	iter := NewPreOrderIterator(root)
	expected := []int{2, 1, 3}
	index := 0

	for iter.HasNext() {
		val := iter.Next()
		if val != expected[index] {
			t.Errorf("At index %d: expected %d, got %d", index, expected[index], val)
		}
		index++
	}
}

func TestPreOrderIteratorNil(t *testing.T) {
	iter := NewPreOrderIterator(nil)

	if iter.HasNext() {
		t.Error("Nil tree should have no items")
	}
}

func TestRangeIterator(t *testing.T) {
	iter := NewRangeIterator(0, 5, 1)
	expected := []int{0, 1, 2, 3, 4}
	index := 0

	for iter.HasNext() {
		val := iter.Next()
		if val != expected[index] {
			t.Errorf("At index %d: expected %d, got %d", index, expected[index], val)
		}
		index++
	}
}

func TestRangeIteratorStep(t *testing.T) {
	iter := NewRangeIterator(0, 10, 2)
	expected := []int{0, 2, 4, 6, 8}
	index := 0

	for iter.HasNext() {
		val := iter.Next()
		if val != expected[index] {
			t.Errorf("At index %d: expected %d, got %d", index, expected[index], val)
		}
		index++
	}
}

func TestRangeIteratorNegativeStep(t *testing.T) {
	iter := NewRangeIterator(5, 0, -1)
	expected := []int{5, 4, 3, 2, 1}
	index := 0

	for iter.HasNext() {
		val := iter.Next()
		if val != expected[index] {
			t.Errorf("At index %d: expected %d, got %d", index, expected[index], val)
		}
		index++
	}
}

func TestRangeIteratorReset(t *testing.T) {
	iter := NewRangeIterator(0, 3, 1)

	// Consume
	for iter.HasNext() {
		iter.Next()
	}

	iter.Reset()

	if !iter.HasNext() {
		t.Error("Iterator should have items after reset")
	}

	first := iter.Next()
	if first != 0 {
		t.Errorf("First after reset = %d; want 0", first)
	}
}

func TestChannelIterator(t *testing.T) {
	ch := make(chan int, 3)
	ch <- 10
	ch <- 20
	ch <- 30
	close(ch)

	iter := NewChannelIterator(ch)
	expected := []int{10, 20, 30}
	index := 0

	for iter.HasNext() {
		val := iter.Next()
		if val != expected[index] {
			t.Errorf("At index %d: expected %d, got %d", index, expected[index], val)
		}
		index++
	}
}

func TestChannelIteratorEmpty(t *testing.T) {
	ch := make(chan int)
	close(ch)

	iter := NewChannelIterator(ch)

	if iter.HasNext() {
		t.Error("Closed empty channel should have no items")
	}
}

func TestMapIterator(t *testing.T) {
	m := map[string]int{
		"a": 1,
		"b": 2,
	}

	iter := NewMapIterator(m)
	count := 0
	sum := 0

	for iter.HasNext() {
		entry := iter.Next()
		sum += entry.Value
		count++
	}

	if count != 2 {
		t.Errorf("Count = %d; want 2", count)
	}

	if sum != 3 {
		t.Errorf("Sum = %d; want 3", sum)
	}
}

func TestMapIteratorReset(t *testing.T) {
	m := map[string]int{"a": 1}

	iter := NewMapIterator(m)

	// Consume
	for iter.HasNext() {
		iter.Next()
	}

	iter.Reset()

	if !iter.HasNext() {
		t.Error("Iterator should have items after reset")
	}
}

// Benchmark

func BenchmarkSliceIterator(b *testing.B) {
	items := make([]int, 1000)
	for i := range items {
		items[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		iter := NewSliceIterator(items)
		for iter.HasNext() {
			iter.Next()
		}
	}
}

func BenchmarkFilterIterator(b *testing.B) {
	items := make([]int, 1000)
	for i := range items {
		items[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		baseIter := NewSliceIterator(items)
		filterIter := NewFilterIterator(baseIter, func(n int) bool {
			return n%2 == 0
		})
		for filterIter.HasNext() {
			filterIter.Next()
		}
	}
}

func BenchmarkInOrderIterator(b *testing.B) {
	// Build a complete binary tree with 127 nodes
	nodes := make([]*TreeNode, 127)
	for i := range nodes {
		nodes[i] = &TreeNode{Value: i}
	}
	for i := 0; i < 63; i++ {
		nodes[i].Left = nodes[2*i+1]
		nodes[i].Right = nodes[2*i+2]
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		iter := NewInOrderIterator(nodes[0])
		for iter.HasNext() {
			iter.Next()
		}
	}
}
