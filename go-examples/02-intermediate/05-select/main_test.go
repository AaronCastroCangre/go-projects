package main

import (
	"testing"
	"time"
)

func TestFetchWithTimeout_Success(t *testing.T) {
	// Long timeout should succeed
	result, err := fetchWithTimeout(200 * time.Millisecond)

	if err != nil {
		t.Errorf("expected success, got error: %v", err)
	}

	if result != "fetched data" {
		t.Errorf("result = %q; want 'fetched data'", result)
	}
}

func TestFetchWithTimeout_Timeout(t *testing.T) {
	// Short timeout should fail
	_, err := fetchWithTimeout(10 * time.Millisecond)

	if err == nil {
		t.Error("expected timeout error, got nil")
	}
}

func TestFirstResponse(t *testing.T) {
	result := firstResponse(
		func() string {
			time.Sleep(100 * time.Millisecond)
			return "slow"
		},
		func() string {
			time.Sleep(10 * time.Millisecond)
			return "fast"
		},
	)

	// Should return "fast" since it responds first
	if result != "fast" {
		t.Errorf("result = %q; want 'fast'", result)
	}
}

func TestProduce(t *testing.T) {
	ch := produce("test", 3)

	var results []string
	for msg := range ch {
		results = append(results, msg)
	}

	if len(results) != 3 {
		t.Errorf("len(results) = %d; want 3", len(results))
	}
}

func TestSelectWithDefault(t *testing.T) {
	ch := make(chan int)

	var received bool
	select {
	case <-ch:
		received = true
	default:
		received = false
	}

	if received {
		t.Error("should not have received from empty channel")
	}
}

func TestSelectWithBufferedChannel(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 42

	var result int
	select {
	case result = <-ch:
	default:
		t.Error("should have received from buffered channel")
	}

	if result != 42 {
		t.Errorf("result = %d; want 42", result)
	}
}

func TestSelectTimeout(t *testing.T) {
	ch := make(chan int)

	start := time.Now()

	select {
	case <-ch:
		t.Error("should not receive from channel")
	case <-time.After(50 * time.Millisecond):
		// Expected
	}

	elapsed := time.Since(start)
	if elapsed < 50*time.Millisecond {
		t.Errorf("elapsed = %v; should be at least 50ms", elapsed)
	}
}

func TestSelectMultipleChannels(t *testing.T) {
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 1)

	ch1 <- 1
	ch2 <- 2

	var results []int

	for i := 0; i < 2; i++ {
		select {
		case v := <-ch1:
			results = append(results, v)
		case v := <-ch2:
			results = append(results, v)
		}
	}

	if len(results) != 2 {
		t.Errorf("len(results) = %d; want 2", len(results))
	}

	// Both values should be present
	sum := 0
	for _, v := range results {
		sum += v
	}
	if sum != 3 {
		t.Errorf("sum = %d; want 3", sum)
	}
}

func TestSelectSend(t *testing.T) {
	ch := make(chan int, 1)

	var sent bool
	select {
	case ch <- 42:
		sent = true
	default:
		sent = false
	}

	if !sent {
		t.Error("should have been able to send to buffered channel")
	}

	if <-ch != 42 {
		t.Error("received wrong value")
	}
}

func TestSelectSendBlocked(t *testing.T) {
	ch := make(chan int) // unbuffered

	var sent bool
	select {
	case ch <- 42:
		sent = true
	default:
		sent = false
	}

	if sent {
		t.Error("should not have sent to unbuffered channel with no receiver")
	}
}

func TestHeartbeat(t *testing.T) {
	hb := Heartbeat(20 * time.Millisecond)

	count := 0
	timeout := time.After(100 * time.Millisecond)

loop:
	for {
		select {
		case <-hb:
			count++
			if count >= 3 {
				break loop
			}
		case <-timeout:
			break loop
		}
	}

	if count < 3 {
		t.Errorf("count = %d; want at least 3", count)
	}
}

func TestDebounce(t *testing.T) {
	input := make(chan string, 10)
	output := Debounce(input, 50*time.Millisecond)

	// Send rapid inputs
	input <- "a"
	input <- "b"
	input <- "c"

	// Wait for debounce
	time.Sleep(100 * time.Millisecond)
	close(input)

	var results []string
	for v := range output {
		results = append(results, v)
	}

	// Should only get the last value due to debouncing
	if len(results) != 1 {
		t.Errorf("len(results) = %d; want 1", len(results))
	}

	if len(results) > 0 && results[0] != "c" {
		t.Errorf("result = %q; want 'c'", results[0])
	}
}

func TestOrDone(t *testing.T) {
	done := make(chan struct{})
	input := make(chan int, 5)

	for i := 1; i <= 5; i++ {
		input <- i
	}
	close(input)

	output := OrDone(done, input)

	var results []int
	for v := range output {
		results = append(results, v)
	}

	if len(results) != 5 {
		t.Errorf("len(results) = %d; want 5", len(results))
	}
}

func TestOrDone_Cancelled(t *testing.T) {
	done := make(chan struct{})
	input := make(chan int)

	output := OrDone(done, input)

	// Close done to cancel
	close(done)

	// Give goroutine time to process
	time.Sleep(10 * time.Millisecond)

	select {
	case _, ok := <-output:
		if ok {
			t.Error("output should be closed")
		}
	case <-time.After(50 * time.Millisecond):
		t.Error("timeout waiting for output to close")
	}
}

func TestNilChannelInSelect(t *testing.T) {
	var nilCh chan int
	readyCh := make(chan int, 1)
	readyCh <- 42

	var result int
	select {
	case result = <-nilCh:
		t.Error("should not receive from nil channel")
	case result = <-readyCh:
		// Expected
	}

	if result != 42 {
		t.Errorf("result = %d; want 42", result)
	}
}

// Benchmark tests

func BenchmarkSelectTwoChannels(b *testing.B) {
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 1)

	go func() {
		for i := 0; i < b.N; i++ {
			ch1 <- i
		}
	}()

	go func() {
		for i := 0; i < b.N; i++ {
			ch2 <- i
		}
	}()

	b.ResetTimer()
	for i := 0; i < b.N*2; i++ {
		select {
		case <-ch1:
		case <-ch2:
		}
	}
}

func BenchmarkSelectWithDefault(b *testing.B) {
	ch := make(chan int, 1)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		select {
		case ch <- i:
		default:
			<-ch
		}
	}
}
