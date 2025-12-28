// Package main demonstrates Go goroutines
package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	// ===================
	// Basic Goroutine
	// ===================
	fmt.Println("=== Basic Goroutine ===")

	// Start a goroutine
	go sayHello("World")

	// Main goroutine continues
	fmt.Println("Main: continuing...")

	// Wait to see goroutine output
	time.Sleep(100 * time.Millisecond)

	// ===================
	// Multiple Goroutines
	// ===================
	fmt.Println("\n=== Multiple Goroutines ===")

	for i := 1; i <= 5; i++ {
		go func(n int) {
			fmt.Printf("Goroutine %d started\n", n)
			time.Sleep(time.Duration(n*10) * time.Millisecond)
			fmt.Printf("Goroutine %d finished\n", n)
		}(i) // Pass i as argument to avoid closure issues
	}

	time.Sleep(200 * time.Millisecond)

	// ===================
	// WaitGroup
	// ===================
	fmt.Println("\n=== WaitGroup ===")

	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1) // Increment counter before starting goroutine

		go func(n int) {
			defer wg.Done() // Decrement counter when done
			fmt.Printf("Worker %d starting\n", n)
			time.Sleep(time.Duration(n*50) * time.Millisecond)
			fmt.Printf("Worker %d done\n", n)
		}(i)
	}

	wg.Wait() // Block until counter is 0
	fmt.Println("All workers finished")

	// ===================
	// Goroutine with Return Value (using channel)
	// ===================
	fmt.Println("\n=== Goroutine with Return Value ===")

	resultChan := make(chan int)

	go func() {
		result := compute(5)
		resultChan <- result
	}()

	result := <-resultChan
	fmt.Printf("Result: %d\n", result)

	// ===================
	// Anonymous Functions as Goroutines
	// ===================
	fmt.Println("\n=== Anonymous Function Goroutines ===")

	done := make(chan bool)

	go func() {
		fmt.Println("Anonymous goroutine running")
		time.Sleep(50 * time.Millisecond)
		done <- true
	}()

	<-done
	fmt.Println("Anonymous goroutine finished")

	// ===================
	// Concurrent Workers
	// ===================
	fmt.Println("\n=== Concurrent Workers ===")

	jobs := []int{1, 2, 3, 4, 5}
	results := ProcessJobs(jobs, 3) // 3 workers

	fmt.Printf("Results: %v\n", results)

	// ===================
	// Race Condition Example
	// ===================
	fmt.Println("\n=== Race Condition (Unsafe) ===")

	counter := 0
	var wg2 sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			counter++ // DATA RACE: multiple goroutines modify same variable
		}()
	}

	wg2.Wait()
	fmt.Printf("Counter (unsafe): %d (might not be 1000)\n", counter)

	// ===================
	// Mutex for Safe Access
	// ===================
	fmt.Println("\n=== Mutex (Safe) ===")

	safeCounter := &SafeCounter{}
	var wg3 sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg3.Add(1)
		go func() {
			defer wg3.Done()
			safeCounter.Increment()
		}()
	}

	wg3.Wait()
	fmt.Printf("Counter (mutex): %d\n", safeCounter.Value())

	// ===================
	// RWMutex
	// ===================
	fmt.Println("\n=== RWMutex ===")

	cache := NewCache()

	var wg4 sync.WaitGroup

	// Writers
	for i := 0; i < 3; i++ {
		wg4.Add(1)
		go func(n int) {
			defer wg4.Done()
			key := fmt.Sprintf("key%d", n)
			cache.Set(key, n*10)
			fmt.Printf("Writer: set %s = %d\n", key, n*10)
		}(i)
	}

	// Readers
	for i := 0; i < 5; i++ {
		wg4.Add(1)
		go func(n int) {
			defer wg4.Done()
			time.Sleep(10 * time.Millisecond) // Let writers go first
			key := fmt.Sprintf("key%d", n%3)
			val, ok := cache.Get(key)
			fmt.Printf("Reader %d: get %s = %v (found: %t)\n", n, key, val, ok)
		}(i)
	}

	wg4.Wait()

	// ===================
	// Atomic Operations
	// ===================
	fmt.Println("\n=== Atomic Operations ===")

	var atomicCounter int64 = 0
	var wg5 sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg5.Add(1)
		go func() {
			defer wg5.Done()
			atomic.AddInt64(&atomicCounter, 1)
		}()
	}

	wg5.Wait()
	fmt.Printf("Counter (atomic): %d\n", atomicCounter)

	// ===================
	// Once
	// ===================
	fmt.Println("\n=== sync.Once ===")

	var once sync.Once
	var wg6 sync.WaitGroup

	initFunc := func() {
		fmt.Println("Initialization (runs only once)")
	}

	for i := 0; i < 5; i++ {
		wg6.Add(1)
		go func(n int) {
			defer wg6.Done()
			once.Do(initFunc)
			fmt.Printf("Goroutine %d after init\n", n)
		}(i)
	}

	wg6.Wait()

	// ===================
	// Goroutine Pool
	// ===================
	fmt.Println("\n=== Goroutine Pool ===")

	pool := NewWorkerPool(3)

	for i := 1; i <= 10; i++ {
		taskID := i
		pool.Submit(func() {
			fmt.Printf("Task %d running on goroutine\n", taskID)
			time.Sleep(20 * time.Millisecond)
		})
	}

	pool.Wait()
	fmt.Println("All pool tasks completed")

	// ===================
	// Goroutine Info
	// ===================
	fmt.Println("\n=== Goroutine Info ===")
	fmt.Printf("NumGoroutine: %d\n", runtime.NumGoroutine())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
	fmt.Printf("NumCPU: %d\n", runtime.NumCPU())
}

// sayHello prints a greeting
func sayHello(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// compute simulates computation
func compute(n int) int {
	time.Sleep(50 * time.Millisecond)
	return n * n
}

// SafeCounter is a thread-safe counter using mutex
type SafeCounter struct {
	mu    sync.Mutex
	value int
}

// Increment increases the counter
func (c *SafeCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

// Value returns the current count
func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// Cache is a thread-safe cache using RWMutex
type Cache struct {
	mu    sync.RWMutex
	items map[string]interface{}
}

// NewCache creates a new cache
func NewCache() *Cache {
	return &Cache{
		items: make(map[string]interface{}),
	}
}

// Get retrieves a value (uses read lock)
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.items[key]
	return val, ok
}

// Set stores a value (uses write lock)
func (c *Cache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = value
}

// ProcessJobs processes jobs concurrently with limited workers
func ProcessJobs(jobs []int, numWorkers int) []int {
	var wg sync.WaitGroup
	results := make([]int, len(jobs))
	var mu sync.Mutex
	jobChan := make(chan struct {
		index int
		value int
	}, len(jobs))

	// Send jobs
	for i, job := range jobs {
		jobChan <- struct {
			index int
			value int
		}{i, job}
	}
	close(jobChan)

	// Start workers
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for job := range jobChan {
				result := job.value * 2 // Process job
				mu.Lock()
				results[job.index] = result
				mu.Unlock()
			}
		}(w)
	}

	wg.Wait()
	return results
}

// WorkerPool manages a pool of worker goroutines
type WorkerPool struct {
	tasks chan func()
	wg    sync.WaitGroup
}

// NewWorkerPool creates a worker pool with n workers
func NewWorkerPool(n int) *WorkerPool {
	pool := &WorkerPool{
		tasks: make(chan func(), 100),
	}

	for i := 0; i < n; i++ {
		go pool.worker()
	}

	return pool
}

// worker processes tasks from the channel
func (p *WorkerPool) worker() {
	for task := range p.tasks {
		task()
		p.wg.Done()
	}
}

// Submit adds a task to the pool
func (p *WorkerPool) Submit(task func()) {
	p.wg.Add(1)
	p.tasks <- task
}

// Wait waits for all tasks to complete
func (p *WorkerPool) Wait() {
	p.wg.Wait()
	close(p.tasks)
}
