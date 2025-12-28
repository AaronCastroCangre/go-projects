// Package main demonstrates Go select statement
package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// ===================
	// Basic Select
	// ===================
	fmt.Println("=== Basic Select ===")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch1 <- "from channel 1"
	}()

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch2 <- "from channel 2"
	}()

	// Wait for either channel
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}

	// ===================
	// Select with Default
	// ===================
	fmt.Println("\n=== Select with Default (Non-Blocking) ===")

	ch := make(chan int)

	select {
	case val := <-ch:
		fmt.Printf("Received: %d\n", val)
	default:
		fmt.Println("No value available (non-blocking)")
	}

	// ===================
	// Select with Timeout
	// ===================
	fmt.Println("\n=== Select with Timeout ===")

	slowCh := make(chan string)

	go func() {
		time.Sleep(200 * time.Millisecond)
		slowCh <- "slow response"
	}()

	select {
	case msg := <-slowCh:
		fmt.Println(msg)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("Timeout: no response within 100ms")
	}

	// ===================
	// Select with Ticker
	// ===================
	fmt.Println("\n=== Select with Ticker ===")

	ticker := time.NewTicker(50 * time.Millisecond)
	done := make(chan bool)

	go func() {
		time.Sleep(175 * time.Millisecond)
		done <- true
	}()

	count := 0
tickerLoop:
	for {
		select {
		case <-ticker.C:
			count++
			fmt.Printf("Tick %d\n", count)
		case <-done:
			ticker.Stop()
			fmt.Println("Ticker stopped")
			break tickerLoop
		}
	}

	// ===================
	// Select for Send and Receive
	// ===================
	fmt.Println("\n=== Select for Send and Receive ===")

	sendCh := make(chan int, 1)
	recvCh := make(chan int, 1)
	recvCh <- 42

	select {
	case sendCh <- 1:
		fmt.Println("Sent 1 to sendCh")
	case val := <-recvCh:
		fmt.Printf("Received %d from recvCh\n", val)
	}

	// ===================
	// Nil Channel in Select
	// ===================
	fmt.Println("\n=== Nil Channel in Select ===")

	var nilCh chan int // nil channel - blocks forever
	fastCh := make(chan int, 1)
	fastCh <- 100

	select {
	case val := <-nilCh:
		fmt.Printf("From nil channel: %d\n", val)
	case val := <-fastCh:
		fmt.Printf("From fast channel: %d (nil channel was skipped)\n", val)
	}

	// ===================
	// Multiple Goroutines with Select
	// ===================
	fmt.Println("\n=== Multiple Goroutines with Select ===")

	results := make(chan int, 3)
	quit := make(chan bool)

	// Start workers
	for i := 1; i <= 3; i++ {
		go worker(i, results, quit)
	}

	// Collect results
	for i := 0; i < 3; i++ {
		result := <-results
		fmt.Printf("Got result: %d\n", result)
	}

	// Signal all workers to quit
	close(quit)
	time.Sleep(50 * time.Millisecond)

	// ===================
	// Fan-In with Select
	// ===================
	fmt.Println("\n=== Fan-In with Select ===")

	merged := merge(
		produce("A", 3),
		produce("B", 3),
		produce("C", 3),
	)

	for msg := range merged {
		fmt.Println(msg)
	}

	// ===================
	// Timeout Pattern
	// ===================
	fmt.Println("\n=== Timeout Pattern ===")

	result, err := fetchWithTimeout(50 * time.Millisecond)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Result: %s\n", result)
	}

	// ===================
	// Rate Limiting with Select
	// ===================
	fmt.Println("\n=== Rate Limiting ===")

	requests := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)

	limiter := time.Tick(50 * time.Millisecond)

	for req := range requests {
		<-limiter // Wait for rate limiter
		fmt.Printf("Request %d processed at %s\n", req, time.Now().Format("15:04:05.000"))
	}

	// ===================
	// Bursty Rate Limiting
	// ===================
	fmt.Println("\n=== Bursty Rate Limiting ===")

	burstyLimiter := make(chan time.Time, 3)

	// Fill initial burst
	for i := 0; i < 3; i++ {
		burstyLimiter <- time.Now()
	}

	// Refill periodically
	go func() {
		for t := range time.Tick(50 * time.Millisecond) {
			select {
			case burstyLimiter <- t:
			default:
			}
		}
	}()

	burstyRequests := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		burstyRequests <- i
	}
	close(burstyRequests)

	for req := range burstyRequests {
		<-burstyLimiter
		fmt.Printf("Bursty request %d at %s\n", req, time.Now().Format("15:04:05.000"))
	}

	// ===================
	// First Response Wins
	// ===================
	fmt.Println("\n=== First Response Wins ===")

	winner := firstResponse(
		func() string {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			return "Server A"
		},
		func() string {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			return "Server B"
		},
		func() string {
			time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
			return "Server C"
		},
	)
	fmt.Printf("Winner: %s\n", winner)
}

// worker simulates work and can be cancelled
func worker(id int, results chan<- int, quit <-chan bool) {
	for {
		select {
		case <-quit:
			fmt.Printf("Worker %d: quitting\n", id)
			return
		default:
			// Simulate work
			time.Sleep(20 * time.Millisecond)
			select {
			case results <- id * 10:
			default:
			}
			return
		}
	}
}

// produce generates messages on a channel
func produce(prefix string, count int) <-chan string {
	ch := make(chan string)
	go func() {
		for i := 1; i <= count; i++ {
			time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
			ch <- fmt.Sprintf("%s-%d", prefix, i)
		}
		close(ch)
	}()
	return ch
}

// merge combines multiple channels into one using select
func merge(channels ...<-chan string) <-chan string {
	merged := make(chan string)

	go func() {
		// Track active channels
		active := make([]<-chan string, len(channels))
		copy(active, channels)

		for len(active) > 0 {
			// Build select cases dynamically
			for i := 0; i < len(active); {
				select {
				case msg, ok := <-active[i]:
					if !ok {
						// Channel closed, remove it
						active = append(active[:i], active[i+1:]...)
						continue
					}
					merged <- msg
				default:
				}
				i++
			}
			time.Sleep(10 * time.Millisecond)
		}
		close(merged)
	}()

	return merged
}

// fetchWithTimeout simulates a fetch with timeout
func fetchWithTimeout(timeout time.Duration) (string, error) {
	resultCh := make(chan string)

	go func() {
		// Simulate slow fetch
		time.Sleep(100 * time.Millisecond)
		resultCh <- "fetched data"
	}()

	select {
	case result := <-resultCh:
		return result, nil
	case <-time.After(timeout):
		return "", fmt.Errorf("timeout after %v", timeout)
	}
}

// firstResponse returns the first response from multiple sources
func firstResponse(fns ...func() string) string {
	ch := make(chan string, len(fns))

	for _, fn := range fns {
		go func(f func() string) {
			ch <- f()
		}(fn)
	}

	return <-ch // Return first response
}

// Heartbeat returns a channel that sends at regular intervals
func Heartbeat(interval time.Duration) <-chan time.Time {
	heartbeat := make(chan time.Time)
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for t := range ticker.C {
			heartbeat <- t
		}
	}()
	return heartbeat
}

// Debounce waits for input to settle before processing
func Debounce(input <-chan string, delay time.Duration) <-chan string {
	output := make(chan string)

	go func() {
		var latest string
		var timer <-chan time.Time

		for {
			select {
			case val, ok := <-input:
				if !ok {
					if latest != "" {
						output <- latest
					}
					close(output)
					return
				}
				latest = val
				timer = time.After(delay)
			case <-timer:
				if latest != "" {
					output <- latest
					latest = ""
				}
			}
		}
	}()

	return output
}

// OrDone wraps a channel to support cancellation
func OrDone(done <-chan struct{}, c <-chan int) <-chan int {
	stream := make(chan int)
	go func() {
		defer close(stream)
		for {
			select {
			case <-done:
				return
			case v, ok := <-c:
				if !ok {
					return
				}
				select {
				case stream <- v:
				case <-done:
					return
				}
			}
		}
	}()
	return stream
}
