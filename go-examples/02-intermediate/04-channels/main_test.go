package main

import (
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestUnbufferedChannel(t *testing.T) {
	ch := make(chan int)

	go func() {
		ch <- 42
	}()

	val := <-ch
	if val != 42 {
		t.Errorf("received %d; want 42", val)
	}
}

func TestBufferedChannel(t *testing.T) {
	ch := make(chan int, 3)

	ch <- 1
	ch <- 2
	ch <- 3

	if len(ch) != 3 {
		t.Errorf("len(ch) = %d; want 3", len(ch))
	}

	if cap(ch) != 3 {
		t.Errorf("cap(ch) = %d; want 3", cap(ch))
	}

	values := []int{<-ch, <-ch, <-ch}
	expected := []int{1, 2, 3}

	if !reflect.DeepEqual(values, expected) {
		t.Errorf("received %v; want %v", values, expected)
	}
}

func TestChannelClose(t *testing.T) {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	close(ch)

	// Should be able to receive remaining values
	val1 := <-ch
	val2 := <-ch

	if val1 != 1 || val2 != 2 {
		t.Errorf("received %d, %d; want 1, 2", val1, val2)
	}

	// After channel is empty and closed, receive returns zero value
	val3, ok := <-ch
	if ok {
		t.Error("channel should be closed")
	}
	if val3 != 0 {
		t.Errorf("closed channel should return zero value, got %d", val3)
	}
}

func TestChannelRange(t *testing.T) {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)

	var values []int
	for v := range ch {
		values = append(values, v)
	}

	expected := []int{1, 2, 3}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("received %v; want %v", values, expected)
	}
}

func TestGenerate(t *testing.T) {
	ch := generate(1, 2, 3)

	var values []int
	for v := range ch {
		values = append(values, v)
	}

	expected := []int{1, 2, 3}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("generate produced %v; want %v", values, expected)
	}
}

func TestSquare(t *testing.T) {
	input := generate(1, 2, 3)
	output := square(input)

	var values []int
	for v := range output {
		values = append(values, v)
	}

	expected := []int{1, 4, 9}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("square produced %v; want %v", values, expected)
	}
}

func TestAddTen(t *testing.T) {
	input := generate(1, 2, 3)
	output := addTen(input)

	var values []int
	for v := range output {
		values = append(values, v)
	}

	expected := []int{11, 12, 13}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("addTen produced %v; want %v", values, expected)
	}
}

func TestPipeline(t *testing.T) {
	// Stage 1: Generate
	numbers := generate(1, 2, 3)

	// Stage 2: Square
	squares := square(numbers)

	// Stage 3: Add 10
	final := addTen(squares)

	var results []int
	for v := range final {
		results = append(results, v)
	}

	// 1^2+10=11, 2^2+10=14, 3^2+10=19
	expected := []int{11, 14, 19}
	if !reflect.DeepEqual(results, expected) {
		t.Errorf("pipeline produced %v; want %v", results, expected)
	}
}

func TestFanIn(t *testing.T) {
	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)

	ch1 <- "one"
	ch2 <- "two"
	close(ch1)
	close(ch2)

	merged := fanIn(ch1, ch2)

	var results []string
	for v := range merged {
		results = append(results, v)
	}

	if len(results) != 2 {
		t.Errorf("fanIn produced %d values; want 2", len(results))
	}
}

func TestProduce(t *testing.T) {
	ch := Produce(5)

	var values []int
	for v := range ch {
		values = append(values, v)
	}

	expected := []int{0, 1, 2, 3, 4}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("Produce(5) = %v; want %v", values, expected)
	}
}

func TestConsume(t *testing.T) {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)

	values := Consume(ch)

	expected := []int{1, 2, 3}
	if !reflect.DeepEqual(values, expected) {
		t.Errorf("Consume = %v; want %v", values, expected)
	}
}

func TestSum(t *testing.T) {
	nums := make(chan int, 5)
	done := make(chan int)

	nums <- 1
	nums <- 2
	nums <- 3
	nums <- 4
	nums <- 5
	close(nums)

	go Sum(nums, done)

	result := <-done
	if result != 15 {
		t.Errorf("Sum = %d; want 15", result)
	}
}

func TestRequest(t *testing.T) {
	requests := make(chan Request)

	// Server
	go func() {
		for req := range requests {
			req.Response <- req.Value * 2
		}
	}()

	// Client
	response := make(chan int)
	requests <- Request{Value: 21, Response: response}

	result := <-response
	if result != 42 {
		t.Errorf("Request response = %d; want 42", result)
	}

	close(requests)
}

func TestSemaphore(t *testing.T) {
	maxConcurrent := 2
	sem := make(chan struct{}, maxConcurrent)

	var wg sync.WaitGroup
	maxObserved := 0
	var mu sync.Mutex

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			mu.Lock()
			current := len(sem)
			if current > maxObserved {
				maxObserved = current
			}
			mu.Unlock()

			time.Sleep(10 * time.Millisecond)
		}()
	}

	wg.Wait()

	if maxObserved > maxConcurrent {
		t.Errorf("maxObserved = %d; should not exceed %d", maxObserved, maxConcurrent)
	}
}

func TestDoneChannel(t *testing.T) {
	done := make(chan struct{})
	started := make(chan struct{})
	finished := make(chan struct{})

	go func() {
		close(started)
		for {
			select {
			case <-done:
				close(finished)
				return
			default:
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()

	<-started           // Wait for goroutine to start
	close(done)         // Signal to stop

	select {
	case <-finished:
		// OK - goroutine stopped
	case <-time.After(100 * time.Millisecond):
		t.Error("goroutine did not stop in time")
	}
}

// Benchmark tests

func BenchmarkUnbufferedChannel(b *testing.B) {
	ch := make(chan int)

	go func() {
		for i := 0; i < b.N; i++ {
			<-ch
		}
	}()

	for i := 0; i < b.N; i++ {
		ch <- i
	}
}

func BenchmarkBufferedChannel(b *testing.B) {
	ch := make(chan int, 100)

	go func() {
		for i := 0; i < b.N; i++ {
			<-ch
		}
	}()

	for i := 0; i < b.N; i++ {
		ch <- i
	}
}

func BenchmarkPipeline(b *testing.B) {
	for i := 0; i < b.N; i++ {
		nums := generate(1, 2, 3, 4, 5)
		squared := square(nums)
		final := addTen(squared)

		for range final {
			// Consume
		}
	}
}
