package main

import (
	"strings"
	"testing"
)

func TestRealImage(t *testing.T) {
	img := NewRealImage("test.jpg")

	if img.GetFilename() != "test.jpg" {
		t.Errorf("GetFilename() = %q; want 'test.jpg'", img.GetFilename())
	}

	display := img.Display()
	if !strings.Contains(display, "test.jpg") {
		t.Error("Display should contain filename")
	}
}

func TestProxyImage(t *testing.T) {
	proxy := NewProxyImage("test.jpg")

	if proxy.GetFilename() != "test.jpg" {
		t.Errorf("GetFilename() = %q; want 'test.jpg'", proxy.GetFilename())
	}

	// Real image should not be loaded yet
	if proxy.realImage != nil {
		t.Error("Real image should not be loaded before Display")
	}

	// Display triggers loading
	display := proxy.Display()
	if !strings.Contains(display, "test.jpg") {
		t.Error("Display should contain filename")
	}

	// Real image should now be loaded
	if proxy.realImage == nil {
		t.Error("Real image should be loaded after Display")
	}
}

func TestProxyImageCaching(t *testing.T) {
	proxy := NewProxyImage("test.jpg")

	// First display
	proxy.Display()
	firstImage := proxy.realImage

	// Second display - should use cached image
	proxy.Display()
	secondImage := proxy.realImage

	if firstImage != secondImage {
		t.Error("Proxy should cache the real image")
	}
}

func TestSecureDocument(t *testing.T) {
	doc := NewSecureDocument("Test Doc")

	if doc.GetTitle() != "Test Doc" {
		t.Errorf("GetTitle() = %q; want 'Test Doc'", doc.GetTitle())
	}

	err := doc.Write("content")
	if err != nil {
		t.Errorf("Write error: %v", err)
	}

	if doc.Read() != "content" {
		t.Errorf("Read() = %q; want 'content'", doc.Read())
	}
}

func TestDocumentProxyAdmin(t *testing.T) {
	doc := NewSecureDocument("Test")
	proxy := NewDocumentProxy(doc, "admin")

	err := proxy.Write("admin content")
	if err != nil {
		t.Errorf("Admin should be able to write: %v", err)
	}

	if proxy.Read() != "admin content" {
		t.Error("Should be able to read written content")
	}
}

func TestDocumentProxyEditor(t *testing.T) {
	doc := NewSecureDocument("Test")
	proxy := NewDocumentProxy(doc, "editor")

	err := proxy.Write("editor content")
	if err != nil {
		t.Errorf("Editor should be able to write: %v", err)
	}
}

func TestDocumentProxyViewer(t *testing.T) {
	doc := NewSecureDocument("Test")
	adminProxy := NewDocumentProxy(doc, "admin")
	viewerProxy := NewDocumentProxy(doc, "viewer")

	adminProxy.Write("secret content")

	// Viewer can read
	content := viewerProxy.Read()
	if content != "secret content" {
		t.Errorf("Viewer should read content: got %q", content)
	}

	// Viewer cannot write
	err := viewerProxy.Write("hacked")
	if err == nil {
		t.Error("Viewer should not be able to write")
	}
}

func TestDocumentProxyAccessLog(t *testing.T) {
	doc := NewSecureDocument("Test")
	proxy := NewDocumentProxy(doc, "admin")

	proxy.Read()
	proxy.Write("content")

	logs := proxy.GetAccessLog()
	if len(logs) != 2 {
		t.Errorf("expected 2 log entries, got %d", len(logs))
	}
}

func TestSlowDataService(t *testing.T) {
	service := NewSlowDataService()

	data := service.GetData("key1")
	if !strings.Contains(data, "key1") {
		t.Error("Data should contain key")
	}

	stats := service.GetStats()
	if stats.Calls != 1 {
		t.Errorf("Calls = %d; want 1", stats.Calls)
	}
}

func TestCachingProxy(t *testing.T) {
	service := NewSlowDataService()
	proxy := NewCachingProxy(service)

	// First call - cache miss
	data1 := proxy.GetData("key1")
	if !strings.Contains(data1, "key1") {
		t.Error("Data should contain key")
	}

	// Second call - cache hit
	data2 := proxy.GetData("key1")
	if data1 != data2 {
		t.Error("Cached data should be the same")
	}

	stats := proxy.GetStats()
	if stats.CacheMisses != 1 {
		t.Errorf("CacheMisses = %d; want 1", stats.CacheMisses)
	}
	if stats.CacheHits != 1 {
		t.Errorf("CacheHits = %d; want 1", stats.CacheHits)
	}
}

func TestCachingProxyClearCache(t *testing.T) {
	service := NewSlowDataService()
	proxy := NewCachingProxy(service)

	proxy.GetData("key1")
	proxy.ClearCache()
	proxy.GetData("key1")

	stats := proxy.GetStats()
	if stats.CacheMisses != 2 {
		t.Errorf("After clear, CacheMisses = %d; want 2", stats.CacheMisses)
	}
}

func TestRemoteProxy(t *testing.T) {
	proxy := NewRemoteProxy("http://test.com", 3)

	result, err := proxy.Execute("GET /test")
	if err != nil {
		t.Fatalf("Execute error: %v", err)
	}

	if !strings.Contains(result, "test.com") {
		t.Error("Result should contain server URL")
	}

	if !strings.Contains(result, "GET /test") {
		t.Error("Result should contain command")
	}
}

func TestRemoteProxyAutoConnect(t *testing.T) {
	proxy := NewRemoteProxy("http://test.com", 3)

	if proxy.connected {
		t.Error("Should not be connected initially")
	}

	proxy.Execute("test")

	if !proxy.connected {
		t.Error("Should be connected after Execute")
	}
}

func TestSimpleCalculator(t *testing.T) {
	calc := &SimpleCalculator{}

	if calc.Add(2, 3) != 5 {
		t.Error("Add(2, 3) should be 5")
	}

	if calc.Multiply(4, 5) != 20 {
		t.Error("Multiply(4, 5) should be 20")
	}
}

func TestLoggingCalculator(t *testing.T) {
	calc := NewLoggingCalculator()

	result := calc.Add(2, 3)
	if result != 5 {
		t.Errorf("Add(2, 3) = %d; want 5", result)
	}

	result = calc.Multiply(4, 5)
	if result != 20 {
		t.Errorf("Multiply(4, 5) = %d; want 20", result)
	}

	logs := calc.GetLogs()
	if len(logs) != 2 {
		t.Errorf("expected 2 logs, got %d", len(logs))
	}

	if !strings.Contains(logs[0], "Add") {
		t.Error("First log should contain Add")
	}

	if !strings.Contains(logs[1], "Multiply") {
		t.Error("Second log should contain Multiply")
	}
}

func TestLoggingCalculatorInterface(t *testing.T) {
	var calc Calculator = NewLoggingCalculator()

	result := calc.Add(1, 1)
	if result != 2 {
		t.Errorf("Add(1, 1) = %d; want 2", result)
	}
}

// Benchmark

func BenchmarkDirectAccess(b *testing.B) {
	service := NewSlowDataService()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.GetData("key")
	}
}

func BenchmarkCachingProxy(b *testing.B) {
	service := NewSlowDataService()
	proxy := NewCachingProxy(service)

	// Prime the cache
	proxy.GetData("key")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		proxy.GetData("key")
	}
}

func BenchmarkLoggingCalculator(b *testing.B) {
	calc := NewLoggingCalculator()

	for i := 0; i < b.N; i++ {
		calc.Add(1, 2)
	}
}
