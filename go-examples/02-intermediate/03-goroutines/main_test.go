package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestSafeCounter(t *testing.T) {
	counter := &SafeCounter{}

	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Increment()
		}()
	}

	wg.Wait()

	if counter.Value() != 1000 {
		t.Errorf("SafeCounter.Value() = %d; want 1000", counter.Value())
	}
}

func TestSafeCounterConcurrentReadWrite(t *testing.T) {
	counter := &SafeCounter{}

	var wg sync.WaitGroup

	// Writers
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Increment()
		}()
	}

	// Readers
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = counter.Value()
		}()
	}

	wg.Wait()

	if counter.Value() != 100 {
		t.Errorf("SafeCounter.Value() = %d; want 100", counter.Value())
	}
}

func TestCache(t *testing.T) {
	cache := NewCache()

	// Test Set and Get
	cache.Set("key1", "value1")

	val, ok := cache.Get("key1")
	if !ok {
		t.Error("Expected key1 to exist")
	}
	if val != "value1" {
		t.Errorf("Get(key1) = %v; want value1", val)
	}

	// Test non-existent key
	_, ok = cache.Get("nonexistent")
	if ok {
		t.Error("Expected nonexistent key to not exist")
	}
}

func TestCacheConcurrent(t *testing.T) {
	cache := NewCache()

	var wg sync.WaitGroup

	// Concurrent writes
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			cache.Set("key", n)
		}(i)
	}

	// Concurrent reads
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cache.Get("key")
		}()
	}

	wg.Wait()

	// Just verify no panic occurred
	_, ok := cache.Get("key")
	if !ok {
		t.Error("Expected key to exist after concurrent writes")
	}
}

func TestProcessJobs(t *testing.T) {
	jobs := []int{1, 2, 3, 4, 5}
	results := ProcessJobs(jobs, 3)

	if len(results) != len(jobs) {
		t.Errorf("len(results) = %d; want %d", len(results), len(jobs))
	}

	// Each result should be job * 2
	for i, result := range results {
		expected := jobs[i] * 2
		if result != expected {
			t.Errorf("results[%d] = %d; want %d", i, result, expected)
		}
	}
}

func TestProcessJobsEmpty(t *testing.T) {
	jobs := []int{}
	results := ProcessJobs(jobs, 3)

	if len(results) != 0 {
		t.Errorf("ProcessJobs with empty input should return empty slice")
	}
}

func TestWorkerPool(t *testing.T) {
	pool := NewWorkerPool(3)

	var counter int64

	for i := 0; i < 10; i++ {
		pool.Submit(func() {
			atomic.AddInt64(&counter, 1)
		})
	}

	pool.Wait()

	if counter != 10 {
		t.Errorf("counter = %d; want 10", counter)
	}
}

func TestCompute(t *testing.T) {
	result := compute(5)
	if result != 25 {
		t.Errorf("compute(5) = %d; want 25", result)
	}
}

func TestWaitGroupPattern(t *testing.T) {
	var wg sync.WaitGroup
	results := make([]int, 5)

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			results[index] = index * 2
		}(i)
	}

	wg.Wait()

	for i, result := range results {
		expected := i * 2
		if result != expected {
			t.Errorf("results[%d] = %d; want %d", i, result, expected)
		}
	}
}

func TestOnce(t *testing.T) {
	var once sync.Once
	counter := 0

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			once.Do(func() {
				counter++
			})
		}()
	}

	wg.Wait()

	if counter != 1 {
		t.Errorf("counter = %d; want 1 (sync.Once should run exactly once)", counter)
	}
}

func TestAtomicCounter(t *testing.T) {
	var counter int64
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}

	wg.Wait()

	if counter != 1000 {
		t.Errorf("atomic counter = %d; want 1000", counter)
	}
}

// Benchmark tests

func BenchmarkSafeCounter(b *testing.B) {
	counter := &SafeCounter{}

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			counter.Increment()
		}
	})
}

func BenchmarkAtomicCounter(b *testing.B) {
	var counter int64

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			atomic.AddInt64(&counter, 1)
		}
	})
}

func BenchmarkCacheRead(b *testing.B) {
	cache := NewCache()
	cache.Set("key", "value")

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			cache.Get("key")
		}
	})
}

func BenchmarkCacheWrite(b *testing.B) {
	cache := NewCache()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			cache.Set("key", "value")
		}
	})
}

func BenchmarkWorkerPool(b *testing.B) {
	pool := NewWorkerPool(4)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pool.Submit(func() {
			// Empty task
		})
	}
	pool.Wait()
}
