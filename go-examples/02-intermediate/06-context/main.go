// Package main demonstrates Go context package
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	// ===================
	// Background Context
	// ===================
	fmt.Println("=== Background Context ===")

	ctx := context.Background()
	fmt.Printf("Background context: %v\n", ctx)

	// ===================
	// TODO Context
	// ===================
	fmt.Println("\n=== TODO Context ===")

	todoCtx := context.TODO()
	fmt.Printf("TODO context: %v (use as placeholder)\n", todoCtx)

	// ===================
	// Context with Cancel
	// ===================
	fmt.Println("\n=== Context with Cancel ===")

	ctx, cancel := context.WithCancel(context.Background())

	go func(ctx context.Context) {
		for {
			select {
			case <-ctx.Done():
				fmt.Printf("Goroutine: cancelled (%v)\n", ctx.Err())
				return
			default:
				fmt.Println("Goroutine: working...")
				time.Sleep(50 * time.Millisecond)
			}
		}
	}(ctx)

	time.Sleep(150 * time.Millisecond)
	cancel() // Cancel the context
	time.Sleep(50 * time.Millisecond)

	// ===================
	// Context with Timeout
	// ===================
	fmt.Println("\n=== Context with Timeout ===")

	ctx, cancel = context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel() // Always call cancel to release resources

	select {
	case <-time.After(200 * time.Millisecond):
		fmt.Println("Operation completed")
	case <-ctx.Done():
		fmt.Printf("Timeout: %v\n", ctx.Err())
	}

	// ===================
	// Context with Deadline
	// ===================
	fmt.Println("\n=== Context with Deadline ===")

	deadline := time.Now().Add(100 * time.Millisecond)
	ctx, cancel = context.WithDeadline(context.Background(), deadline)
	defer cancel()

	if d, ok := ctx.Deadline(); ok {
		fmt.Printf("Deadline: %v\n", d)
	}

	select {
	case <-time.After(200 * time.Millisecond):
		fmt.Println("Operation completed")
	case <-ctx.Done():
		fmt.Printf("Deadline exceeded: %v\n", ctx.Err())
	}

	// ===================
	// Context with Value
	// ===================
	fmt.Println("\n=== Context with Value ===")

	type contextKey string
	const (
		userIDKey    contextKey = "userID"
		requestIDKey contextKey = "requestID"
	)

	ctx = context.WithValue(context.Background(), userIDKey, "user-123")
	ctx = context.WithValue(ctx, requestIDKey, "req-456")

	// Retrieve values
	if userID, ok := ctx.Value(userIDKey).(string); ok {
		fmt.Printf("User ID: %s\n", userID)
	}

	if requestID, ok := ctx.Value(requestIDKey).(string); ok {
		fmt.Printf("Request ID: %s\n", requestID)
	}

	// ===================
	// Passing Context to Functions
	// ===================
	fmt.Println("\n=== Passing Context to Functions ===")

	ctx, cancel = context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	result, err := fetchData(ctx)
	if err != nil {
		fmt.Printf("fetchData error: %v\n", err)
	} else {
		fmt.Printf("fetchData result: %s\n", result)
	}

	// ===================
	// Cancellation Propagation
	// ===================
	fmt.Println("\n=== Cancellation Propagation ===")

	ctx, cancel = context.WithCancel(context.Background())

	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(ctx, i, &wg)
	}

	time.Sleep(100 * time.Millisecond)
	cancel() // Cancel all workers
	wg.Wait()
	fmt.Println("All workers stopped")

	// ===================
	// Context in HTTP Requests
	// ===================
	fmt.Println("\n=== Context in HTTP Requests ===")

	ctx, cancel = context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err = makeHTTPRequest(ctx)
	if err != nil {
		fmt.Printf("HTTP request error: %v\n", err)
	}

	// ===================
	// Context Cause (Go 1.20+)
	// ===================
	fmt.Println("\n=== Context Cause ===")

	ctx, cancelCause := context.WithCancelCause(context.Background())
	customError := errors.New("custom cancellation reason")

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancelCause(customError)
	}()

	<-ctx.Done()
	fmt.Printf("Context error: %v\n", ctx.Err())
	fmt.Printf("Context cause: %v\n", context.Cause(ctx))

	// ===================
	// Context AfterFunc (Go 1.21+)
	// ===================
	fmt.Println("\n=== Context AfterFunc ===")

	ctx, cancel = context.WithCancel(context.Background())

	stop := context.AfterFunc(ctx, func() {
		fmt.Println("AfterFunc: context was cancelled")
	})

	// Can stop the callback before context is cancelled
	_ = stop // stop() would prevent the callback

	cancel()
	time.Sleep(50 * time.Millisecond)

	// ===================
	// Context Best Practices
	// ===================
	fmt.Println("\n=== Context Best Practices ===")
	fmt.Println("1. Pass context as first parameter (ctx context.Context)")
	fmt.Println("2. Never store context in a struct")
	fmt.Println("3. Never pass nil context, use context.TODO()")
	fmt.Println("4. Use context values only for request-scoped data")
	fmt.Println("5. Always call cancel function when done")
	fmt.Println("6. Don't pass context through channels")
}

// fetchData simulates fetching data with context
func fetchData(ctx context.Context) (string, error) {
	// Check if already cancelled
	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	select {
	case <-time.After(100 * time.Millisecond):
		return "data fetched successfully", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// worker simulates a worker that respects context cancellation
func worker(ctx context.Context, id int, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker %d: stopped (%v)\n", id, ctx.Err())
			return
		default:
			fmt.Printf("Worker %d: working\n", id)
			time.Sleep(30 * time.Millisecond)
		}
	}
}

// makeHTTPRequest demonstrates context with HTTP
func makeHTTPRequest(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", "https://example.com", nil)
	if err != nil {
		return err
	}

	client := &http.Client{}
	_, err = client.Do(req)
	return err
}

// Service demonstrates context usage in a service
type Service struct {
	timeout time.Duration
}

// NewService creates a new service
func NewService(timeout time.Duration) *Service {
	return &Service{timeout: timeout}
}

// DoWork performs work with context
func (s *Service) DoWork(ctx context.Context, data string) (string, error) {
	// Create a timeout context from the parent
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	resultCh := make(chan string)
	errCh := make(chan error)

	go func() {
		// Simulate work
		time.Sleep(50 * time.Millisecond)
		resultCh <- "processed: " + data
	}()

	select {
	case result := <-resultCh:
		return result, nil
	case err := <-errCh:
		return "", err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Pipeline demonstrates context in a pipeline
func Pipeline(ctx context.Context, input <-chan int) <-chan int {
	output := make(chan int)

	go func() {
		defer close(output)

		for {
			select {
			case <-ctx.Done():
				return
			case val, ok := <-input:
				if !ok {
					return
				}
				select {
				case output <- val * 2:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return output
}

// Retry retries a function with context
func Retry(ctx context.Context, maxAttempts int, fn func() error) error {
	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := fn(); err != nil {
			lastErr = err
			fmt.Printf("Attempt %d failed: %v\n", attempt, err)

			// Wait before retry (with context check)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt*100) * time.Millisecond):
			}
			continue
		}

		return nil
	}

	return fmt.Errorf("all %d attempts failed: %w", maxAttempts, lastErr)
}

// WithRequestID adds request ID to context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, "requestID", requestID)
}

// GetRequestID retrieves request ID from context
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value("requestID").(string); ok {
		return id
	}
	return ""
}
