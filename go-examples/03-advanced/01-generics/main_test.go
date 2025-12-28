package main

import (
	"reflect"
	"testing"
)

func TestMin(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		if Min(3, 5) != 3 {
			t.Error("Min(3, 5) should be 3")
		}
	})

	t.Run("float64", func(t *testing.T) {
		if Min(3.14, 2.71) != 2.71 {
			t.Error("Min(3.14, 2.71) should be 2.71")
		}
	})

	t.Run("string", func(t *testing.T) {
		if Min("apple", "banana") != "apple" {
			t.Error("Min should return apple")
		}
	})
}

func TestMax(t *testing.T) {
	if Max(3, 5) != 5 {
		t.Error("Max(3, 5) should be 5")
	}

	if Max(3.14, 2.71) != 3.14 {
		t.Error("Max(3.14, 2.71) should be 3.14")
	}
}

func TestSum(t *testing.T) {
	t.Run("int slice", func(t *testing.T) {
		result := Sum([]int{1, 2, 3, 4, 5})
		if result != 15 {
			t.Errorf("Sum = %d; want 15", result)
		}
	})

	t.Run("float64 slice", func(t *testing.T) {
		result := Sum([]float64{1.1, 2.2, 3.3})
		expected := 6.6
		if result < expected-0.01 || result > expected+0.01 {
			t.Errorf("Sum = %f; want %f", result, expected)
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		result := Sum([]int{})
		if result != 0 {
			t.Errorf("Sum of empty = %d; want 0", result)
		}
	})
}

func TestAverage(t *testing.T) {
	result := Average([]int{2, 4, 6, 8, 10})
	if result != 6 {
		t.Errorf("Average = %f; want 6", result)
	}

	result = Average([]int{})
	if result != 0 {
		t.Errorf("Average of empty = %f; want 0", result)
	}
}

func TestStack(t *testing.T) {
	stack := &Stack[int]{}

	if !stack.IsEmpty() {
		t.Error("new stack should be empty")
	}

	stack.Push(1)
	stack.Push(2)
	stack.Push(3)

	if stack.Size() != 3 {
		t.Errorf("Size = %d; want 3", stack.Size())
	}

	if stack.Peek() != 3 {
		t.Errorf("Peek = %d; want 3", stack.Peek())
	}

	if stack.Pop() != 3 {
		t.Error("Pop should return 3")
	}

	if stack.Size() != 2 {
		t.Errorf("Size after pop = %d; want 2", stack.Size())
	}
}

func TestStackEmpty(t *testing.T) {
	stack := &Stack[int]{}

	// Pop from empty should return zero value
	result := stack.Pop()
	if result != 0 {
		t.Errorf("Pop from empty = %d; want 0", result)
	}

	// Peek from empty should return zero value
	result = stack.Peek()
	if result != 0 {
		t.Errorf("Peek from empty = %d; want 0", result)
	}
}

func TestPair(t *testing.T) {
	pair := NewPair("key", 42)

	if pair.First != "key" {
		t.Errorf("First = %q; want key", pair.First)
	}

	if pair.Second != 42 {
		t.Errorf("Second = %d; want 42", pair.Second)
	}

	swapped := pair.Swap()
	if swapped.First != 42 {
		t.Errorf("Swapped.First = %d; want 42", swapped.First)
	}
}

func TestMap(t *testing.T) {
	input := []int{1, 2, 3}
	result := Map(input, func(n int) int { return n * 2 })
	expected := []int{2, 4, 6}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Map = %v; want %v", result, expected)
	}
}

func TestMapTypeConversion(t *testing.T) {
	input := []int{1, 2, 3}
	result := Map(input, func(n int) string {
		return string(rune('a' + n - 1))
	})
	expected := []string{"a", "b", "c"}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Map = %v; want %v", result, expected)
	}
}

func TestFilter(t *testing.T) {
	input := []int{1, 2, 3, 4, 5, 6}
	result := Filter(input, func(n int) bool { return n%2 == 0 })
	expected := []int{2, 4, 6}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Filter = %v; want %v", result, expected)
	}
}

func TestReduce(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}

	sum := Reduce(input, 0, func(acc, n int) int { return acc + n })
	if sum != 15 {
		t.Errorf("Reduce sum = %d; want 15", sum)
	}

	product := Reduce(input, 1, func(acc, n int) int { return acc * n })
	if product != 120 {
		t.Errorf("Reduce product = %d; want 120", product)
	}
}

func TestOptional(t *testing.T) {
	some := Some(42)
	none := None[int]()

	if !some.HasValue() {
		t.Error("Some should have value")
	}

	if none.HasValue() {
		t.Error("None should not have value")
	}

	if some.Get() != 42 {
		t.Errorf("Some.Get = %d; want 42", some.Get())
	}

	if some.GetOrDefault(0) != 42 {
		t.Error("GetOrDefault on Some should return value")
	}

	if none.GetOrDefault(99) != 99 {
		t.Error("GetOrDefault on None should return default")
	}
}

func TestOptionalPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("None.Get should panic")
		}
	}()

	none := None[int]()
	none.Get()
}

func TestCache(t *testing.T) {
	cache := NewCache[string, int]()

	cache.Set("one", 1)
	cache.Set("two", 2)

	if val, ok := cache.Get("one"); !ok || val != 1 {
		t.Errorf("Get(one) = %d, %t; want 1, true", val, ok)
	}

	if _, ok := cache.Get("three"); ok {
		t.Error("Get(three) should return false")
	}

	cache.Delete("one")
	if _, ok := cache.Get("one"); ok {
		t.Error("Get(one) after delete should return false")
	}
}

func TestKeys(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	keys := Keys(m)

	if len(keys) != 3 {
		t.Errorf("len(Keys) = %d; want 3", len(keys))
	}
}

func TestValues(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	values := Values(m)

	if len(values) != 2 {
		t.Errorf("len(Values) = %d; want 2", len(values))
	}
}

func TestSortSlice(t *testing.T) {
	input := []int{3, 1, 4, 1, 5, 9}
	result := SortSlice(input)
	expected := []int{1, 1, 3, 4, 5, 9}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("SortSlice = %v; want %v", result, expected)
	}

	// Original should be unchanged
	if input[0] != 3 {
		t.Error("SortSlice should not modify original")
	}
}

func TestLinkedList(t *testing.T) {
	list := &LinkedList[int]{}

	list.Append(1)
	list.Append(2)
	list.Append(3)

	if list.Length() != 3 {
		t.Errorf("Length = %d; want 3", list.Length())
	}

	slice := list.ToSlice()
	expected := []int{1, 2, 3}

	if !reflect.DeepEqual(slice, expected) {
		t.Errorf("ToSlice = %v; want %v", slice, expected)
	}
}

func TestContains(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}

	if !Contains(slice, 3) {
		t.Error("Contains(3) should be true")
	}

	if Contains(slice, 10) {
		t.Error("Contains(10) should be false")
	}
}

func TestUnique(t *testing.T) {
	input := []int{1, 2, 2, 3, 3, 3, 4}
	result := Unique(input)
	expected := []int{1, 2, 3, 4}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Unique = %v; want %v", result, expected)
	}
}

// Benchmarks

func BenchmarkSum(b *testing.B) {
	nums := make([]int, 1000)
	for i := range nums {
		nums[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Sum(nums)
	}
}

func BenchmarkStackPush(b *testing.B) {
	stack := &Stack[int]{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		stack.Push(i)
	}
}

func BenchmarkMap(b *testing.B) {
	nums := make([]int, 100)
	for i := range nums {
		nums[i] = i
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Map(nums, func(n int) int { return n * 2 })
	}
}
