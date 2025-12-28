// Package main demonstrates the Middleware pattern
// Middleware is a Go-idiomatic pattern for chaining handlers
package main

import (
	"fmt"
	"strings"
	"time"
)

// ===================
// HTTP-like Handler
// ===================

// Context represents request/response context
type Context struct {
	Request  *Request
	Response *Response
	Values   map[string]interface{}
	aborted  bool
}

// Request represents an HTTP-like request
type Request struct {
	Method  string
	Path    string
	Headers map[string]string
	Body    string
}

// Response represents an HTTP-like response
type Response struct {
	Status  int
	Headers map[string]string
	Body    string
}

func NewContext(req *Request) *Context {
	return &Context{
		Request:  req,
		Response: &Response{Status: 200, Headers: make(map[string]string)},
		Values:   make(map[string]interface{}),
	}
}

func (c *Context) Set(key string, value interface{}) {
	c.Values[key] = value
}

func (c *Context) Get(key string) (interface{}, bool) {
	val, ok := c.Values[key]
	return val, ok
}

func (c *Context) Abort() {
	c.aborted = true
}

func (c *Context) IsAborted() bool {
	return c.aborted
}

// Handler processes a context
type Handler func(*Context)

// Middleware wraps a handler
type Middleware func(Handler) Handler

// ===================
// Middleware Chain
// ===================

// Chain combines middlewares into a single handler
func Chain(handler Handler, middlewares ...Middleware) Handler {
	// Apply in reverse order so first middleware runs first
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

// ===================
// Common Middlewares
// ===================

// Logging middleware logs requests
func Logging() Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) {
			start := time.Now()
			fmt.Printf("[LOG] Started %s %s\n", ctx.Request.Method, ctx.Request.Path)

			next(ctx)

			duration := time.Since(start)
			fmt.Printf("[LOG] Completed %s %s in %v - Status: %d\n",
				ctx.Request.Method, ctx.Request.Path, duration, ctx.Response.Status)
		}
	}
}

// Recovery middleware recovers from panics
func Recovery() Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) {
			defer func() {
				if err := recover(); err != nil {
					fmt.Printf("[RECOVERY] Recovered from panic: %v\n", err)
					ctx.Response.Status = 500
					ctx.Response.Body = "Internal Server Error"
				}
			}()
			next(ctx)
		}
	}
}

// Auth middleware checks authorization
func Auth(validToken string) Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) {
			token := ctx.Request.Headers["Authorization"]

			if token == "" {
				fmt.Println("[AUTH] No token provided")
				ctx.Response.Status = 401
				ctx.Response.Body = "Unauthorized"
				ctx.Abort()
				return
			}

			if token != "Bearer "+validToken {
				fmt.Println("[AUTH] Invalid token")
				ctx.Response.Status = 403
				ctx.Response.Body = "Forbidden"
				ctx.Abort()
				return
			}

			fmt.Println("[AUTH] Token valid")
			ctx.Set("authenticated", true)
			next(ctx)
		}
	}
}

// RateLimit middleware limits requests
func RateLimit(maxRequests int) Middleware {
	requestCount := 0
	return func(next Handler) Handler {
		return func(ctx *Context) {
			requestCount++
			if requestCount > maxRequests {
				fmt.Printf("[RATE_LIMIT] Exceeded limit (%d/%d)\n", requestCount, maxRequests)
				ctx.Response.Status = 429
				ctx.Response.Body = "Too Many Requests"
				ctx.Abort()
				return
			}
			fmt.Printf("[RATE_LIMIT] Request %d of %d\n", requestCount, maxRequests)
			next(ctx)
		}
	}
}

// CORS middleware adds CORS headers
func CORS(allowedOrigins []string) Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) {
			origin := ctx.Request.Headers["Origin"]

			for _, allowed := range allowedOrigins {
				if origin == allowed || allowed == "*" {
					ctx.Response.Headers["Access-Control-Allow-Origin"] = origin
					ctx.Response.Headers["Access-Control-Allow-Methods"] = "GET, POST, PUT, DELETE"
					ctx.Response.Headers["Access-Control-Allow-Headers"] = "Content-Type, Authorization"
					break
				}
			}

			fmt.Printf("[CORS] Origin: %s\n", origin)
			next(ctx)
		}
	}
}

// Timeout middleware adds request timeout
func Timeout(duration time.Duration) Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) {
			done := make(chan bool, 1)

			go func() {
				next(ctx)
				done <- true
			}()

			select {
			case <-done:
				// Completed normally
			case <-time.After(duration):
				fmt.Println("[TIMEOUT] Request timed out")
				ctx.Response.Status = 504
				ctx.Response.Body = "Gateway Timeout"
				ctx.Abort()
			}
		}
	}
}

// RequestID middleware adds a request ID
func RequestID() Middleware {
	counter := 0
	return func(next Handler) Handler {
		return func(ctx *Context) {
			counter++
			requestID := fmt.Sprintf("req-%d-%d", time.Now().UnixNano(), counter)
			ctx.Set("request_id", requestID)
			ctx.Response.Headers["X-Request-ID"] = requestID
			fmt.Printf("[REQUEST_ID] %s\n", requestID)
			next(ctx)
		}
	}
}

// ContentType middleware sets content type
func ContentType(contentType string) Middleware {
	return func(next Handler) Handler {
		return func(ctx *Context) {
			ctx.Response.Headers["Content-Type"] = contentType
			next(ctx)
		}
	}
}

// ===================
// Pipeline Pattern
// ===================

// Pipeline is a series of processors
type Pipeline[T any] struct {
	processors []func(T) T
}

func NewPipeline[T any]() *Pipeline[T] {
	return &Pipeline[T]{processors: []func(T) T{}}
}

func (p *Pipeline[T]) Add(processor func(T) T) *Pipeline[T] {
	p.processors = append(p.processors, processor)
	return p
}

func (p *Pipeline[T]) Execute(input T) T {
	result := input
	for _, processor := range p.processors {
		result = processor(result)
	}
	return result
}

// ===================
// Message Processing Pipeline
// ===================

// Message represents a message to process
type Message struct {
	Content  string
	Metadata map[string]string
}

func NewMessage(content string) *Message {
	return &Message{
		Content:  content,
		Metadata: make(map[string]string),
	}
}

// Message processors
func Sanitize(msg *Message) *Message {
	msg.Content = strings.TrimSpace(msg.Content)
	msg.Metadata["sanitized"] = "true"
	return msg
}

func UpperCase(msg *Message) *Message {
	msg.Content = strings.ToUpper(msg.Content)
	msg.Metadata["uppercased"] = "true"
	return msg
}

func AddTimestamp(msg *Message) *Message {
	msg.Metadata["timestamp"] = time.Now().Format(time.RFC3339)
	return msg
}

func Validate(msg *Message) *Message {
	if len(msg.Content) == 0 {
		msg.Metadata["valid"] = "false"
		msg.Metadata["error"] = "empty content"
	} else {
		msg.Metadata["valid"] = "true"
	}
	return msg
}

// ===================
// Filter Chain
// ===================

// Filter processes items
type Filter[T any] func(T) (T, bool)

// FilterChain runs multiple filters
type FilterChain[T any] struct {
	filters []Filter[T]
}

func NewFilterChain[T any]() *FilterChain[T] {
	return &FilterChain[T]{filters: []Filter[T]{}}
}

func (f *FilterChain[T]) Add(filter Filter[T]) *FilterChain[T] {
	f.filters = append(f.filters, filter)
	return f
}

func (f *FilterChain[T]) Process(item T) (T, bool) {
	current := item
	for _, filter := range f.filters {
		var ok bool
		current, ok = filter(current)
		if !ok {
			return current, false
		}
	}
	return current, true
}

// Number filters
func PositiveFilter(n int) (int, bool) {
	return n, n > 0
}

func EvenFilter(n int) (int, bool) {
	return n, n%2 == 0
}

func MultiplyBy2(n int) (int, bool) {
	return n * 2, true
}

func LessThan100(n int) (int, bool) {
	return n, n < 100
}

func main() {
	fmt.Println("=== Middleware Pattern ===")
	fmt.Println("Go-idiomatic chain of handlers")
	fmt.Println()

	// ===================
	// HTTP Middleware
	// ===================
	fmt.Println("=== HTTP Middleware ===")

	// Define the actual handler
	apiHandler := func(ctx *Context) {
		if ctx.IsAborted() {
			return
		}
		ctx.Response.Body = fmt.Sprintf("Hello from %s", ctx.Request.Path)
		ctx.Response.Status = 200
	}

	// Chain middlewares
	handler := Chain(
		apiHandler,
		Recovery(),
		Logging(),
		RequestID(),
		ContentType("application/json"),
	)

	// Simulate request
	req := &Request{
		Method:  "GET",
		Path:    "/api/users",
		Headers: map[string]string{},
	}

	ctx := NewContext(req)
	handler(ctx)

	fmt.Printf("Response Status: %d\n", ctx.Response.Status)
	fmt.Printf("Response Body: %s\n", ctx.Response.Body)
	fmt.Printf("Response Headers: %v\n", ctx.Response.Headers)

	// ===================
	// Auth Middleware
	// ===================
	fmt.Println("\n=== Auth Middleware ===")

	protectedHandler := Chain(
		apiHandler,
		Logging(),
		Auth("secret-token"),
	)

	// Without token
	req1 := &Request{Method: "GET", Path: "/protected", Headers: map[string]string{}}
	ctx1 := NewContext(req1)
	protectedHandler(ctx1)
	fmt.Printf("Without token - Status: %d, Body: %s\n", ctx1.Response.Status, ctx1.Response.Body)

	// With valid token
	req2 := &Request{
		Method:  "GET",
		Path:    "/protected",
		Headers: map[string]string{"Authorization": "Bearer secret-token"},
	}
	ctx2 := NewContext(req2)
	protectedHandler(ctx2)
	fmt.Printf("With token - Status: %d, Body: %s\n", ctx2.Response.Status, ctx2.Response.Body)

	// ===================
	// CORS Middleware
	// ===================
	fmt.Println("\n=== CORS Middleware ===")

	corsHandler := Chain(
		apiHandler,
		CORS([]string{"http://localhost:3000", "https://example.com"}),
	)

	req3 := &Request{
		Method:  "GET",
		Path:    "/api/data",
		Headers: map[string]string{"Origin": "http://localhost:3000"},
	}
	ctx3 := NewContext(req3)
	corsHandler(ctx3)
	fmt.Printf("CORS Headers: %v\n", ctx3.Response.Headers)

	// ===================
	// Message Pipeline
	// ===================
	fmt.Println("\n=== Message Pipeline ===")

	pipeline := NewPipeline[*Message]()
	pipeline.
		Add(Sanitize).
		Add(Validate).
		Add(UpperCase).
		Add(AddTimestamp)

	msg := NewMessage("   hello world   ")
	result := pipeline.Execute(msg)

	fmt.Printf("Original: '   hello world   '\n")
	fmt.Printf("Processed: '%s'\n", result.Content)
	fmt.Printf("Metadata: %v\n", result.Metadata)

	// ===================
	// Filter Chain
	// ===================
	fmt.Println("\n=== Filter Chain ===")

	chain := NewFilterChain[int]()
	chain.
		Add(PositiveFilter).
		Add(EvenFilter).
		Add(MultiplyBy2).
		Add(LessThan100)

	numbers := []int{-2, 0, 2, 4, 6, 50, 60}
	fmt.Printf("Testing numbers: %v\n", numbers)

	for _, n := range numbers {
		result, passed := chain.Process(n)
		if passed {
			fmt.Printf("  %d -> %d (passed)\n", n, result)
		} else {
			fmt.Printf("  %d (filtered out)\n", n)
		}
	}
}
