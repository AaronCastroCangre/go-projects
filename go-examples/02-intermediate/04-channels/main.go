// Package main demonstrates Go channels
package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	// ===================
	// Basic Channels
	// ===================
	fmt.Println("=== Basic Channels ===")

	// Create unbuffered channel
	ch := make(chan string)

	// Send in goroutine (unbuffered blocks until received)
	go func() {
		ch <- "Hello from goroutine!"
	}()

	// Receive (blocks until message available)
	msg := <-ch
	fmt.Println(msg)

	// ===================
	// Buffered Channels
	// ===================
	fmt.Println("\n=== Buffered Channels ===")

	// Buffered channel with capacity 3
	buffered := make(chan int, 3)

	// Can send without blocking (up to buffer size)
	buffered <- 1
	buffered <- 2
	buffered <- 3
	// buffered <- 4 // This would block!

	fmt.Printf("Length: %d, Capacity: %d\n", len(buffered), cap(buffered))

	// Receive
	fmt.Println(<-buffered) // 1
	fmt.Println(<-buffered) // 2
	fmt.Println(<-buffered) // 3

	// ===================
	// Channel Directions
	// ===================
	fmt.Println("\n=== Channel Directions ===")

	ch2 := make(chan int)

	// Send-only channel
	go sendOnly(ch2)

	// Receive-only channel
	receiveOnly(ch2)

	// ===================
	// Closing Channels
	// ===================
	fmt.Println("\n=== Closing Channels ===")

	jobs := make(chan int, 5)

	// Producer
	go func() {
		for i := 1; i <= 5; i++ {
			jobs <- i
		}
		close(jobs) // Signal no more jobs
	}()

	// Consumer with range
	for job := range jobs {
		fmt.Printf("Processing job %d\n", job)
	}
	fmt.Println("All jobs processed")

	// ===================
	// Check if Channel Closed
	// ===================
	fmt.Println("\n=== Check if Channel Closed ===")

	ch3 := make(chan int, 2)
	ch3 <- 1
	ch3 <- 2
	close(ch3)

	for {
		val, ok := <-ch3
		if !ok {
			fmt.Println("Channel closed")
			break
		}
		fmt.Printf("Received: %d\n", val)
	}

	// ===================
	// Fan-Out Pattern
	// ===================
	fmt.Println("\n=== Fan-Out Pattern ===")

	input := make(chan int, 10)
	results := make(chan int, 10)

	// Start 3 workers
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, input, results, &wg)
	}

	// Send jobs
	for i := 1; i <= 9; i++ {
		input <- i
	}
	close(input)

	// Wait for workers and close results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	for result := range results {
		fmt.Printf("Result: %d\n", result)
	}

	// ===================
	// Fan-In Pattern
	// ===================
	fmt.Println("\n=== Fan-In Pattern ===")

	ch4 := make(chan string)
	ch5 := make(chan string)
	ch6 := make(chan string)

	go func() {
		time.Sleep(10 * time.Millisecond)
		ch4 <- "from channel 1"
		close(ch4)
	}()

	go func() {
		time.Sleep(20 * time.Millisecond)
		ch5 <- "from channel 2"
		close(ch5)
	}()

	go func() {
		time.Sleep(30 * time.Millisecond)
		ch6 <- "from channel 3"
		close(ch6)
	}()

	merged := fanIn(ch4, ch5, ch6)
	for msg := range merged {
		fmt.Println(msg)
	}

	// ===================
	// Pipeline Pattern
	// ===================
	fmt.Println("\n=== Pipeline Pattern ===")

	// Stage 1: Generate numbers
	numbers := generate(1, 2, 3, 4, 5)

	// Stage 2: Square each number
	squares := square(numbers)

	// Stage 3: Add 10 to each
	final := addTen(squares)

	// Consume
	for n := range final {
		fmt.Printf("Final: %d\n", n)
	}

	// ===================
	// Done Channel Pattern
	// ===================
	fmt.Println("\n=== Done Channel Pattern ===")

	done := make(chan struct{})

	go func() {
		for {
			select {
			case <-done:
				fmt.Println("Worker: received done signal")
				return
			default:
				fmt.Println("Worker: doing work...")
				time.Sleep(50 * time.Millisecond)
			}
		}
	}()

	time.Sleep(150 * time.Millisecond)
	close(done) // Signal to stop
	time.Sleep(50 * time.Millisecond)

	// ===================
	// Semaphore Pattern
	// ===================
	fmt.Println("\n=== Semaphore Pattern ===")

	sem := make(chan struct{}, 2) // Allow 2 concurrent operations

	var wg2 sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg2.Add(1)
		go func(id int) {
			defer wg2.Done()

			sem <- struct{}{}        // Acquire
			defer func() { <-sem }() // Release

			fmt.Printf("Task %d: running (concurrent: %d)\n", id, len(sem))
			time.Sleep(50 * time.Millisecond)
		}(i)
	}

	wg2.Wait()
	fmt.Println("All tasks completed")

	// ===================
	// Nil Channel Behavior
	// ===================
	fmt.Println("\n=== Nil Channel Behavior ===")

	var nilCh chan int
	fmt.Printf("Nil channel: %v\n", nilCh)
	// Sending or receiving from nil channel blocks forever
	// nilCh <- 1 // Would block forever
	// <-nilCh    // Would block forever

	// ===================
	// Channel of Channels
	// ===================
	fmt.Println("\n=== Channel of Channels ===")

	requests := make(chan Request)

	// Server
	go func() {
		for req := range requests {
			go func(r Request) {
				r.Response <- r.Value * 2
			}(req)
		}
	}()

	// Client
	response := make(chan int)
	requests <- Request{Value: 21, Response: response}
	fmt.Printf("Response: %d\n", <-response)
	close(requests)

	// ===================
	// Summary
	// ===================
	fmt.Println("\n=== Channel Best Practices ===")
	fmt.Println("1. Close channels from sender, not receiver")
	fmt.Println("2. Use buffered channels for known, bounded work")
	fmt.Println("3. Use unbuffered for synchronization")
	fmt.Println("4. Always handle channel closure with ok idiom")
	fmt.Println("5. Avoid sending on closed channels (panic)")
}

// sendOnly demonstrates send-only channel
func sendOnly(ch chan<- int) {
	ch <- 42
}

// receiveOnly demonstrates receive-only channel
func receiveOnly(ch <-chan int) {
	val := <-ch
	fmt.Printf("Received: %d\n", val)
}

// worker processes jobs from input and sends results to output
func worker(id int, input <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range input {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
		results <- job * 2
	}
}

// fanIn merges multiple channels into one
func fanIn(channels ...<-chan string) <-chan string {
	merged := make(chan string)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan string) {
			defer wg.Done()
			for msg := range c {
				merged <- msg
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(merged)
	}()

	return merged
}

// generate creates a channel with the given values
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

// square squares each number from input
func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * n
		}
		close(out)
	}()
	return out
}

// addTen adds 10 to each number from input
func addTen(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n + 10
		}
		close(out)
	}()
	return out
}

// Request demonstrates channel of channels pattern
type Request struct {
	Value    int
	Response chan int
}

// Sum reads values from a channel and returns their sum
func Sum(nums <-chan int, done chan<- int) {
	sum := 0
	for n := range nums {
		sum += n
	}
	done <- sum
}

// Produce sends n values to the channel
func Produce(n int) <-chan int {
	ch := make(chan int, n)
	go func() {
		for i := 0; i < n; i++ {
			ch <- i
		}
		close(ch)
	}()
	return ch
}

// Consume reads all values from the channel
func Consume(ch <-chan int) []int {
	var result []int
	for v := range ch {
		result = append(result, v)
	}
	return result
}

// Or combines multiple done channels
func Or(channels ...<-chan struct{}) <-chan struct{} {
	switch len(channels) {
	case 0:
		return nil
	case 1:
		return channels[0]
	}

	orDone := make(chan struct{})
	go func() {
		defer close(orDone)

		select {
		case <-channels[0]:
		case <-channels[1]:
		case <-Or(append(channels[2:], orDone)...):
		}
	}()

	return orDone
}
