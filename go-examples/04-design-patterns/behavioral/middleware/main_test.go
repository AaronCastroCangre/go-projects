package main

import (
	"strings"
	"testing"
)

func TestContextSetGet(t *testing.T) {
	ctx := NewContext(&Request{})

	ctx.Set("key", "value")
	val, ok := ctx.Get("key")

	if !ok {
		t.Error("Key should exist")
	}

	if val != "value" {
		t.Errorf("Value = %v; want 'value'", val)
	}
}

func TestContextAbort(t *testing.T) {
	ctx := NewContext(&Request{})

	if ctx.IsAborted() {
		t.Error("Context should not be aborted initially")
	}

	ctx.Abort()

	if !ctx.IsAborted() {
		t.Error("Context should be aborted after Abort()")
	}
}

func TestChain(t *testing.T) {
	called := []string{}

	middleware1 := func(next Handler) Handler {
		return func(ctx *Context) {
			called = append(called, "m1-before")
			next(ctx)
			called = append(called, "m1-after")
		}
	}

	middleware2 := func(next Handler) Handler {
		return func(ctx *Context) {
			called = append(called, "m2-before")
			next(ctx)
			called = append(called, "m2-after")
		}
	}

	handler := func(ctx *Context) {
		called = append(called, "handler")
	}

	chained := Chain(handler, middleware1, middleware2)
	chained(NewContext(&Request{}))

	expected := []string{"m1-before", "m2-before", "handler", "m2-after", "m1-after"}

	if len(called) != len(expected) {
		t.Errorf("Called = %v; want %v", called, expected)
	}

	for i, v := range expected {
		if called[i] != v {
			t.Errorf("called[%d] = %q; want %q", i, called[i], v)
		}
	}
}

func TestLoggingMiddleware(t *testing.T) {
	called := false
	handler := func(ctx *Context) {
		called = true
	}

	logged := Logging()(handler)
	logged(NewContext(&Request{Method: "GET", Path: "/test"}))

	if !called {
		t.Error("Handler should be called")
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	handler := func(ctx *Context) {
		panic("test panic")
	}

	recovered := Recovery()(handler)
	ctx := NewContext(&Request{})
	recovered(ctx)

	if ctx.Response.Status != 500 {
		t.Errorf("Status = %d; want 500", ctx.Response.Status)
	}
}

func TestAuthMiddlewareNoToken(t *testing.T) {
	handler := func(ctx *Context) {
		ctx.Response.Body = "OK"
	}

	authed := Auth("secret")(handler)
	ctx := NewContext(&Request{Headers: map[string]string{}})
	authed(ctx)

	if ctx.Response.Status != 401 {
		t.Errorf("Status = %d; want 401", ctx.Response.Status)
	}

	if !ctx.IsAborted() {
		t.Error("Context should be aborted")
	}
}

func TestAuthMiddlewareInvalidToken(t *testing.T) {
	handler := func(ctx *Context) {}

	authed := Auth("secret")(handler)
	ctx := NewContext(&Request{Headers: map[string]string{"Authorization": "Bearer wrong"}})
	authed(ctx)

	if ctx.Response.Status != 403 {
		t.Errorf("Status = %d; want 403", ctx.Response.Status)
	}
}

func TestAuthMiddlewareValidToken(t *testing.T) {
	handler := func(ctx *Context) {
		ctx.Response.Body = "OK"
	}

	authed := Auth("secret")(handler)
	ctx := NewContext(&Request{Headers: map[string]string{"Authorization": "Bearer secret"}})
	authed(ctx)

	if ctx.Response.Status != 200 {
		t.Errorf("Status = %d; want 200", ctx.Response.Status)
	}

	authenticated, _ := ctx.Get("authenticated")
	if authenticated != true {
		t.Error("authenticated should be true")
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	handler := func(ctx *Context) {
		ctx.Response.Body = "OK"
	}

	limited := RateLimit(2)(handler)

	// First request - OK
	ctx1 := NewContext(&Request{})
	limited(ctx1)
	if ctx1.Response.Status != 200 {
		t.Errorf("Request 1: Status = %d; want 200", ctx1.Response.Status)
	}

	// Second request - OK
	ctx2 := NewContext(&Request{})
	limited(ctx2)
	if ctx2.Response.Status != 200 {
		t.Errorf("Request 2: Status = %d; want 200", ctx2.Response.Status)
	}

	// Third request - Rate limited
	ctx3 := NewContext(&Request{})
	limited(ctx3)
	if ctx3.Response.Status != 429 {
		t.Errorf("Request 3: Status = %d; want 429", ctx3.Response.Status)
	}
}

func TestCORSMiddleware(t *testing.T) {
	handler := func(ctx *Context) {}

	cors := CORS([]string{"http://localhost:3000"})(handler)

	// Matching origin
	ctx := NewContext(&Request{Headers: map[string]string{"Origin": "http://localhost:3000"}})
	cors(ctx)

	if ctx.Response.Headers["Access-Control-Allow-Origin"] != "http://localhost:3000" {
		t.Error("CORS header should be set for matching origin")
	}

	// Non-matching origin
	ctx2 := NewContext(&Request{Headers: map[string]string{"Origin": "http://evil.com"}})
	cors(ctx2)

	if ctx2.Response.Headers["Access-Control-Allow-Origin"] != "" {
		t.Error("CORS header should not be set for non-matching origin")
	}
}

func TestCORSWildcard(t *testing.T) {
	handler := func(ctx *Context) {}

	cors := CORS([]string{"*"})(handler)

	ctx := NewContext(&Request{Headers: map[string]string{"Origin": "http://any.com"}})
	cors(ctx)

	if ctx.Response.Headers["Access-Control-Allow-Origin"] != "http://any.com" {
		t.Error("Wildcard CORS should allow any origin")
	}
}

func TestRequestIDMiddleware(t *testing.T) {
	handler := func(ctx *Context) {}

	withID := RequestID()(handler)
	ctx := NewContext(&Request{})
	withID(ctx)

	requestID, ok := ctx.Get("request_id")
	if !ok {
		t.Error("request_id should be set")
	}

	if !strings.HasPrefix(requestID.(string), "req-") {
		t.Errorf("request_id = %q; should start with 'req-'", requestID)
	}

	if ctx.Response.Headers["X-Request-ID"] == "" {
		t.Error("X-Request-ID header should be set")
	}
}

func TestContentTypeMiddleware(t *testing.T) {
	handler := func(ctx *Context) {}

	withCT := ContentType("application/json")(handler)
	ctx := NewContext(&Request{})
	withCT(ctx)

	if ctx.Response.Headers["Content-Type"] != "application/json" {
		t.Errorf("Content-Type = %q; want 'application/json'", ctx.Response.Headers["Content-Type"])
	}
}

func TestPipeline(t *testing.T) {
	pipeline := NewPipeline[int]()
	pipeline.
		Add(func(n int) int { return n + 1 }).
		Add(func(n int) int { return n * 2 }).
		Add(func(n int) int { return n + 10 })

	result := pipeline.Execute(5)

	// (5 + 1) * 2 + 10 = 22
	if result != 22 {
		t.Errorf("Result = %d; want 22", result)
	}
}

func TestPipelineEmpty(t *testing.T) {
	pipeline := NewPipeline[int]()
	result := pipeline.Execute(5)

	if result != 5 {
		t.Errorf("Empty pipeline should return input: %d; want 5", result)
	}
}

func TestMessageSanitize(t *testing.T) {
	msg := NewMessage("   test   ")
	result := Sanitize(msg)

	if result.Content != "test" {
		t.Errorf("Content = %q; want 'test'", result.Content)
	}

	if result.Metadata["sanitized"] != "true" {
		t.Error("sanitized metadata should be true")
	}
}

func TestMessageUpperCase(t *testing.T) {
	msg := NewMessage("hello")
	result := UpperCase(msg)

	if result.Content != "HELLO" {
		t.Errorf("Content = %q; want 'HELLO'", result.Content)
	}
}

func TestMessageValidate(t *testing.T) {
	// Valid message
	msg1 := NewMessage("content")
	result1 := Validate(msg1)
	if result1.Metadata["valid"] != "true" {
		t.Error("Non-empty message should be valid")
	}

	// Invalid message
	msg2 := NewMessage("")
	result2 := Validate(msg2)
	if result2.Metadata["valid"] != "false" {
		t.Error("Empty message should be invalid")
	}
}

func TestFilterChain(t *testing.T) {
	chain := NewFilterChain[int]()
	chain.
		Add(PositiveFilter).
		Add(EvenFilter)

	// Passes all filters
	result, ok := chain.Process(4)
	if !ok || result != 4 {
		t.Errorf("4 should pass: result=%d, ok=%v", result, ok)
	}

	// Fails positive filter
	result, ok = chain.Process(-2)
	if ok {
		t.Error("-2 should not pass positive filter")
	}

	// Fails even filter
	result, ok = chain.Process(3)
	if ok {
		t.Error("3 should not pass even filter")
	}
}

func TestFilterChainWithTransform(t *testing.T) {
	chain := NewFilterChain[int]()
	chain.
		Add(PositiveFilter).
		Add(MultiplyBy2)

	result, ok := chain.Process(5)
	if !ok {
		t.Error("5 should pass")
	}

	if result != 10 {
		t.Errorf("Result = %d; want 10", result)
	}
}

func TestLessThan100Filter(t *testing.T) {
	result, ok := LessThan100(50)
	if !ok || result != 50 {
		t.Error("50 should pass")
	}

	result, ok = LessThan100(150)
	if ok {
		t.Error("150 should not pass")
	}
}

// Benchmark

func BenchmarkMiddlewareChain(b *testing.B) {
	handler := func(ctx *Context) {
		ctx.Response.Body = "OK"
	}

	chained := Chain(
		handler,
		Logging(),
		Recovery(),
		RequestID(),
		ContentType("application/json"),
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx := NewContext(&Request{Method: "GET", Path: "/test", Headers: map[string]string{}})
		chained(ctx)
	}
}

func BenchmarkPipeline(b *testing.B) {
	pipeline := NewPipeline[int]()
	pipeline.
		Add(func(n int) int { return n + 1 }).
		Add(func(n int) int { return n * 2 }).
		Add(func(n int) int { return n + 10 })

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pipeline.Execute(5)
	}
}

func BenchmarkFilterChain(b *testing.B) {
	chain := NewFilterChain[int]()
	chain.
		Add(PositiveFilter).
		Add(EvenFilter).
		Add(MultiplyBy2).
		Add(LessThan100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		chain.Process(10)
	}
}
