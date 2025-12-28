package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFetchData_Success(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	result, err := fetchData(ctx)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result == "" {
		t.Error("expected non-empty result")
	}
}

func TestFetchData_Timeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := fetchData(ctx)

	if err == nil {
		t.Error("expected timeout error")
	}

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected DeadlineExceeded, got %v", err)
	}
}

func TestFetchData_AlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := fetchData(ctx)

	if err == nil {
		t.Error("expected error for cancelled context")
	}
}

func TestContextWithCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	if ctx.Err() != nil {
		t.Error("context should not be cancelled initially")
	}

	cancel()

	if ctx.Err() == nil {
		t.Error("context should be cancelled after cancel()")
	}

	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Errorf("expected Canceled error, got %v", ctx.Err())
	}
}

func TestContextWithTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	// Should have a deadline
	if _, ok := ctx.Deadline(); !ok {
		t.Error("context should have a deadline")
	}

	// Wait for timeout
	<-ctx.Done()

	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Errorf("expected DeadlineExceeded, got %v", ctx.Err())
	}
}

func TestContextWithDeadline(t *testing.T) {
	deadline := time.Now().Add(50 * time.Millisecond)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	d, ok := ctx.Deadline()
	if !ok {
		t.Error("context should have a deadline")
	}

	if !d.Equal(deadline) {
		t.Errorf("deadline = %v; want %v", d, deadline)
	}
}

func TestContextWithValue(t *testing.T) {
	type key string
	const testKey key = "testKey"

	ctx := context.WithValue(context.Background(), testKey, "testValue")

	value := ctx.Value(testKey)
	if value != "testValue" {
		t.Errorf("value = %v; want 'testValue'", value)
	}

	// Non-existent key
	nilValue := ctx.Value("nonexistent")
	if nilValue != nil {
		t.Errorf("expected nil for non-existent key, got %v", nilValue)
	}
}

func TestContextValueChain(t *testing.T) {
	type key string
	const (
		key1 key = "key1"
		key2 key = "key2"
	)

	ctx := context.Background()
	ctx = context.WithValue(ctx, key1, "value1")
	ctx = context.WithValue(ctx, key2, "value2")

	if ctx.Value(key1) != "value1" {
		t.Error("should find key1 in chain")
	}

	if ctx.Value(key2) != "value2" {
		t.Error("should find key2 in chain")
	}
}

func TestService_DoWork(t *testing.T) {
	service := NewService(200 * time.Millisecond)

	result, err := service.DoWork(context.Background(), "test")

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if result != "processed: test" {
		t.Errorf("result = %q; want 'processed: test'", result)
	}
}

func TestService_DoWork_Timeout(t *testing.T) {
	service := NewService(10 * time.Millisecond)

	_, err := service.DoWork(context.Background(), "test")

	if err == nil {
		t.Error("expected timeout error")
	}
}

func TestPipeline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	input := make(chan int, 3)
	input <- 1
	input <- 2
	input <- 3
	close(input)

	output := Pipeline(ctx, input)

	var results []int
	for v := range output {
		results = append(results, v)
	}

	expected := []int{2, 4, 6}
	for i, v := range expected {
		if results[i] != v {
			t.Errorf("results[%d] = %d; want %d", i, results[i], v)
		}
	}
}

func TestPipeline_Cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	input := make(chan int)
	output := Pipeline(ctx, input)

	cancel()

	// Give goroutine time to process
	time.Sleep(10 * time.Millisecond)

	select {
	case _, ok := <-output:
		if ok {
			t.Error("output should be closed after cancel")
		}
	case <-time.After(50 * time.Millisecond):
		t.Error("timeout waiting for output to close")
	}
}

func TestRetry_Success(t *testing.T) {
	attempts := 0

	err := Retry(context.Background(), 3, func() error {
		attempts++
		if attempts < 2 {
			return errors.New("temporary error")
		}
		return nil
	})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if attempts != 2 {
		t.Errorf("attempts = %d; want 2", attempts)
	}
}

func TestRetry_AllFailed(t *testing.T) {
	err := Retry(context.Background(), 3, func() error {
		return errors.New("permanent error")
	})

	if err == nil {
		t.Error("expected error after all attempts failed")
	}
}

func TestRetry_Cancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	err := Retry(ctx, 3, func() error {
		return errors.New("should not run")
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected Canceled, got %v", err)
	}
}

func TestWithRequestID(t *testing.T) {
	ctx := WithRequestID(context.Background(), "req-123")

	id := GetRequestID(ctx)
	if id != "req-123" {
		t.Errorf("GetRequestID = %q; want 'req-123'", id)
	}
}

func TestGetRequestID_NotSet(t *testing.T) {
	ctx := context.Background()

	id := GetRequestID(ctx)
	if id != "" {
		t.Errorf("GetRequestID should return empty string, got %q", id)
	}
}

func TestContextCancelCause(t *testing.T) {
	customErr := errors.New("custom reason")
	ctx, cancel := context.WithCancelCause(context.Background())

	cancel(customErr)

	if ctx.Err() == nil {
		t.Error("context should be cancelled")
	}

	cause := context.Cause(ctx)
	if !errors.Is(cause, customErr) {
		t.Errorf("cause = %v; want %v", cause, customErr)
	}
}

func TestContextAfterFunc(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	called := false
	context.AfterFunc(ctx, func() {
		called = true
	})

	cancel()
	time.Sleep(10 * time.Millisecond)

	if !called {
		t.Error("AfterFunc should have been called")
	}
}

func TestContextAfterFunc_StoppedBeforeCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	called := false
	stop := context.AfterFunc(ctx, func() {
		called = true
	})

	stopped := stop()
	if !stopped {
		t.Error("stop should return true when function was not yet called")
	}

	cancel()
	time.Sleep(10 * time.Millisecond)

	if called {
		t.Error("AfterFunc should not have been called after stop")
	}
}

// Benchmark tests

func BenchmarkContextWithCancel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_ = ctx
	}
}

func BenchmarkContextWithValue(b *testing.B) {
	type key string
	const testKey key = "key"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := context.WithValue(context.Background(), testKey, i)
		_ = ctx.Value(testKey)
	}
}

func BenchmarkContextWithTimeout(b *testing.B) {
	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		cancel()
		_ = ctx
	}
}
