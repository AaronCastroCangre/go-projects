// Package main demonstrates the Proxy pattern
// Proxy provides a placeholder or surrogate for another object
package main

import (
	"fmt"
	"sync"
	"time"
)

// ===================
// Subject Interface
// ===================

// Image is the subject interface
type Image interface {
	Display() string
	GetFilename() string
}

// ===================
// Real Subject
// ===================

// RealImage is the real implementation
type RealImage struct {
	filename string
	data     string
}

func NewRealImage(filename string) *RealImage {
	img := &RealImage{filename: filename}
	img.loadFromDisk()
	return img
}

func (r *RealImage) loadFromDisk() {
	fmt.Printf("Loading image: %s\n", r.filename)
	// Simulate slow loading
	time.Sleep(10 * time.Millisecond)
	r.data = fmt.Sprintf("[Image data for %s]", r.filename)
}

func (r *RealImage) Display() string {
	return fmt.Sprintf("Displaying: %s", r.data)
}

func (r *RealImage) GetFilename() string {
	return r.filename
}

// ===================
// Proxy (Virtual Proxy)
// ===================

// ProxyImage is a virtual proxy that loads image on demand
type ProxyImage struct {
	filename  string
	realImage *RealImage
	mu        sync.Mutex
}

func NewProxyImage(filename string) *ProxyImage {
	return &ProxyImage{filename: filename}
}

func (p *ProxyImage) Display() string {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.realImage == nil {
		p.realImage = NewRealImage(p.filename)
	}
	return p.realImage.Display()
}

func (p *ProxyImage) GetFilename() string {
	return p.filename
}

// ===================
// Protection Proxy
// ===================

// Document represents a protected document
type Document interface {
	Read() string
	Write(content string) error
	GetTitle() string
}

// SecureDocument is the real document
type SecureDocument struct {
	title   string
	content string
}

func NewSecureDocument(title string) *SecureDocument {
	return &SecureDocument{title: title, content: ""}
}

func (d *SecureDocument) Read() string {
	return d.content
}

func (d *SecureDocument) Write(content string) error {
	d.content = content
	return nil
}

func (d *SecureDocument) GetTitle() string {
	return d.title
}

// DocumentProxy controls access to the document
type DocumentProxy struct {
	document   *SecureDocument
	userRole   string
	accessLog  []string
}

func NewDocumentProxy(doc *SecureDocument, role string) *DocumentProxy {
	return &DocumentProxy{
		document:  doc,
		userRole:  role,
		accessLog: []string{},
	}
}

func (p *DocumentProxy) Read() string {
	log := fmt.Sprintf("[%s] User with role '%s' read document", time.Now().Format("15:04:05"), p.userRole)
	p.accessLog = append(p.accessLog, log)
	return p.document.Read()
}

func (p *DocumentProxy) Write(content string) error {
	if p.userRole != "admin" && p.userRole != "editor" {
		log := fmt.Sprintf("[%s] Write denied for role '%s'", time.Now().Format("15:04:05"), p.userRole)
		p.accessLog = append(p.accessLog, log)
		return fmt.Errorf("access denied: %s cannot write", p.userRole)
	}

	log := fmt.Sprintf("[%s] User with role '%s' wrote to document", time.Now().Format("15:04:05"), p.userRole)
	p.accessLog = append(p.accessLog, log)
	return p.document.Write(content)
}

func (p *DocumentProxy) GetTitle() string {
	return p.document.GetTitle()
}

func (p *DocumentProxy) GetAccessLog() []string {
	return p.accessLog
}

// ===================
// Caching Proxy
// ===================

// DataService represents a data fetching service
type DataService interface {
	GetData(key string) string
	GetStats() ServiceStats
}

// ServiceStats tracks service statistics
type ServiceStats struct {
	Calls      int
	CacheHits  int
	CacheMisses int
}

// SlowDataService is the real service (slow)
type SlowDataService struct {
	callCount int
}

func NewSlowDataService() *SlowDataService {
	return &SlowDataService{}
}

func (s *SlowDataService) GetData(key string) string {
	s.callCount++
	// Simulate slow database call
	time.Sleep(5 * time.Millisecond)
	return fmt.Sprintf("Data for key: %s", key)
}

func (s *SlowDataService) GetStats() ServiceStats {
	return ServiceStats{Calls: s.callCount}
}

// CachingProxy caches results
type CachingProxy struct {
	service     *SlowDataService
	cache       map[string]string
	mu          sync.RWMutex
	cacheHits   int
	cacheMisses int
}

func NewCachingProxy(service *SlowDataService) *CachingProxy {
	return &CachingProxy{
		service: service,
		cache:   make(map[string]string),
	}
}

func (c *CachingProxy) GetData(key string) string {
	c.mu.RLock()
	if data, ok := c.cache[key]; ok {
		c.mu.RUnlock()
		c.mu.Lock()
		c.cacheHits++
		c.mu.Unlock()
		return data
	}
	c.mu.RUnlock()

	// Cache miss
	c.mu.Lock()
	c.cacheMisses++
	c.mu.Unlock()

	data := c.service.GetData(key)

	c.mu.Lock()
	c.cache[key] = data
	c.mu.Unlock()

	return data
}

func (c *CachingProxy) GetStats() ServiceStats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return ServiceStats{
		Calls:       c.service.callCount,
		CacheHits:   c.cacheHits,
		CacheMisses: c.cacheMisses,
	}
}

func (c *CachingProxy) ClearCache() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[string]string)
}

// ===================
// Remote Proxy
// ===================

// RemoteService represents a remote service
type RemoteService interface {
	Execute(command string) (string, error)
}

// RealRemoteService simulates a remote server
type RealRemoteService struct {
	serverURL string
}

func NewRealRemoteService(url string) *RealRemoteService {
	return &RealRemoteService{serverURL: url}
}

func (r *RealRemoteService) Execute(command string) (string, error) {
	// Simulate network call
	time.Sleep(5 * time.Millisecond)
	return fmt.Sprintf("Server [%s] executed: %s", r.serverURL, command), nil
}

// RemoteProxy handles connection and retries
type RemoteProxy struct {
	service    *RealRemoteService
	maxRetries int
	connected  bool
}

func NewRemoteProxy(url string, maxRetries int) *RemoteProxy {
	return &RemoteProxy{
		service:    NewRealRemoteService(url),
		maxRetries: maxRetries,
		connected:  false,
	}
}

func (r *RemoteProxy) Connect() error {
	fmt.Printf("Connecting to remote service...\n")
	time.Sleep(5 * time.Millisecond)
	r.connected = true
	return nil
}

func (r *RemoteProxy) Execute(command string) (string, error) {
	if !r.connected {
		if err := r.Connect(); err != nil {
			return "", err
		}
	}

	var lastErr error
	for i := 0; i < r.maxRetries; i++ {
		result, err := r.service.Execute(command)
		if err == nil {
			return result, nil
		}
		lastErr = err
		time.Sleep(time.Duration(i+1) * time.Millisecond)
	}

	return "", fmt.Errorf("failed after %d retries: %w", r.maxRetries, lastErr)
}

// ===================
// Logging Proxy
// ===================

// Calculator interface
type Calculator interface {
	Add(a, b int) int
	Multiply(a, b int) int
}

// SimpleCalculator is the real implementation
type SimpleCalculator struct{}

func (c *SimpleCalculator) Add(a, b int) int {
	return a + b
}

func (c *SimpleCalculator) Multiply(a, b int) int {
	return a * b
}

// LoggingCalculator is a logging proxy
type LoggingCalculator struct {
	calculator *SimpleCalculator
	logs       []string
}

func NewLoggingCalculator() *LoggingCalculator {
	return &LoggingCalculator{
		calculator: &SimpleCalculator{},
		logs:       []string{},
	}
}

func (l *LoggingCalculator) Add(a, b int) int {
	result := l.calculator.Add(a, b)
	log := fmt.Sprintf("Add(%d, %d) = %d", a, b, result)
	l.logs = append(l.logs, log)
	return result
}

func (l *LoggingCalculator) Multiply(a, b int) int {
	result := l.calculator.Multiply(a, b)
	log := fmt.Sprintf("Multiply(%d, %d) = %d", a, b, result)
	l.logs = append(l.logs, log)
	return result
}

func (l *LoggingCalculator) GetLogs() []string {
	return l.logs
}

func main() {
	fmt.Println("=== Proxy Pattern ===")
	fmt.Println("Placeholder or surrogate for another object")
	fmt.Println()

	// ===================
	// Virtual Proxy
	// ===================
	fmt.Println("=== Virtual Proxy (Lazy Loading) ===")

	images := []Image{
		NewProxyImage("photo1.jpg"),
		NewProxyImage("photo2.jpg"),
		NewProxyImage("photo3.jpg"),
	}

	fmt.Println("Images created (not loaded yet)")

	// Only first image is loaded
	fmt.Println("\nDisplaying first image:")
	fmt.Println(images[0].Display())

	fmt.Println("\nDisplaying first image again (cached):")
	fmt.Println(images[0].Display())

	// ===================
	// Protection Proxy
	// ===================
	fmt.Println("\n=== Protection Proxy ===")

	doc := NewSecureDocument("Secret Report")

	adminProxy := NewDocumentProxy(doc, "admin")
	viewerProxy := NewDocumentProxy(doc, "viewer")

	// Admin can write
	err := adminProxy.Write("Top secret content")
	if err != nil {
		fmt.Printf("Admin write error: %v\n", err)
	} else {
		fmt.Println("Admin write: success")
	}

	// Viewer can read
	content := viewerProxy.Read()
	fmt.Printf("Viewer read: %q\n", content)

	// Viewer cannot write
	err = viewerProxy.Write("Hacked content")
	if err != nil {
		fmt.Printf("Viewer write: %v\n", err)
	}

	fmt.Printf("\nAdmin access log: %v\n", adminProxy.GetAccessLog())
	fmt.Printf("Viewer access log: %v\n", viewerProxy.GetAccessLog())

	// ===================
	// Caching Proxy
	// ===================
	fmt.Println("\n=== Caching Proxy ===")

	slowService := NewSlowDataService()
	cachingService := NewCachingProxy(slowService)

	// First call - cache miss
	fmt.Println(cachingService.GetData("user:1"))
	fmt.Println(cachingService.GetData("user:2"))

	// Second call - cache hit
	fmt.Println(cachingService.GetData("user:1"))
	fmt.Println(cachingService.GetData("user:2"))

	stats := cachingService.GetStats()
	fmt.Printf("Stats: Calls=%d, Hits=%d, Misses=%d\n",
		stats.Calls, stats.CacheHits, stats.CacheMisses)

	// ===================
	// Remote Proxy
	// ===================
	fmt.Println("\n=== Remote Proxy ===")

	remoteProxy := NewRemoteProxy("http://api.example.com", 3)

	result, err := remoteProxy.Execute("GET /users")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println(result)
	}

	// ===================
	// Logging Proxy
	// ===================
	fmt.Println("\n=== Logging Proxy ===")

	calc := NewLoggingCalculator()

	fmt.Printf("5 + 3 = %d\n", calc.Add(5, 3))
	fmt.Printf("4 * 7 = %d\n", calc.Multiply(4, 7))
	fmt.Printf("10 + 20 = %d\n", calc.Add(10, 20))

	fmt.Printf("\nCalculation logs:\n")
	for _, log := range calc.GetLogs() {
		fmt.Printf("  %s\n", log)
	}
}
