// Package main demonstrates the Decorator pattern
// Decorator adds behavior to objects dynamically
package main

import (
	"fmt"
	"strings"
	"time"
)

// ===================
// Component Interface
// ===================

// Notifier sends notifications
type Notifier interface {
	Send(message string) string
}

// ===================
// Concrete Component
// ===================

// BasicNotifier is the base notifier
type BasicNotifier struct{}

func (n *BasicNotifier) Send(message string) string {
	return fmt.Sprintf("Sending: %s", message)
}

// ===================
// Decorators
// ===================

// BaseDecorator wraps a Notifier
type BaseDecorator struct {
	wrapped Notifier
}

// SMSDecorator adds SMS functionality
type SMSDecorator struct {
	BaseDecorator
	phoneNumber string
}

// NewSMSDecorator creates an SMS decorator
func NewSMSDecorator(n Notifier, phone string) *SMSDecorator {
	return &SMSDecorator{
		BaseDecorator: BaseDecorator{wrapped: n},
		phoneNumber:   phone,
	}
}

func (d *SMSDecorator) Send(message string) string {
	result := d.wrapped.Send(message)
	return result + fmt.Sprintf(" + SMS to %s", d.phoneNumber)
}

// EmailDecorator adds email functionality
type EmailDecorator struct {
	BaseDecorator
	email string
}

// NewEmailDecorator creates an email decorator
func NewEmailDecorator(n Notifier, email string) *EmailDecorator {
	return &EmailDecorator{
		BaseDecorator: BaseDecorator{wrapped: n},
		email:         email,
	}
}

func (d *EmailDecorator) Send(message string) string {
	result := d.wrapped.Send(message)
	return result + fmt.Sprintf(" + Email to %s", d.email)
}

// SlackDecorator adds Slack functionality
type SlackDecorator struct {
	BaseDecorator
	channel string
}

// NewSlackDecorator creates a Slack decorator
func NewSlackDecorator(n Notifier, channel string) *SlackDecorator {
	return &SlackDecorator{
		BaseDecorator: BaseDecorator{wrapped: n},
		channel:       channel,
	}
}

func (d *SlackDecorator) Send(message string) string {
	result := d.wrapped.Send(message)
	return result + fmt.Sprintf(" + Slack to %s", d.channel)
}

// ===================
// Data Processing Example
// ===================

// DataSource interface
type DataSource interface {
	WriteData(data string)
	ReadData() string
}

// FileDataSource is the concrete component
type FileDataSource struct {
	filename string
	data     string
}

func NewFileDataSource(filename string) *FileDataSource {
	return &FileDataSource{filename: filename}
}

func (f *FileDataSource) WriteData(data string) {
	f.data = data
	fmt.Printf("Writing to %s: %s\n", f.filename, data)
}

func (f *FileDataSource) ReadData() string {
	fmt.Printf("Reading from %s\n", f.filename)
	return f.data
}

// DataSourceDecorator base decorator
type DataSourceDecorator struct {
	wrapped DataSource
}

// EncryptionDecorator encrypts data
type EncryptionDecorator struct {
	DataSourceDecorator
}

func NewEncryptionDecorator(ds DataSource) *EncryptionDecorator {
	return &EncryptionDecorator{DataSourceDecorator{wrapped: ds}}
}

func (e *EncryptionDecorator) WriteData(data string) {
	encrypted := encrypt(data)
	fmt.Println("Encrypting data...")
	e.wrapped.WriteData(encrypted)
}

func (e *EncryptionDecorator) ReadData() string {
	data := e.wrapped.ReadData()
	fmt.Println("Decrypting data...")
	return decrypt(data)
}

// CompressionDecorator compresses data
type CompressionDecorator struct {
	DataSourceDecorator
}

func NewCompressionDecorator(ds DataSource) *CompressionDecorator {
	return &CompressionDecorator{DataSourceDecorator{wrapped: ds}}
}

func (c *CompressionDecorator) WriteData(data string) {
	compressed := compress(data)
	fmt.Println("Compressing data...")
	c.wrapped.WriteData(compressed)
}

func (c *CompressionDecorator) ReadData() string {
	data := c.wrapped.ReadData()
	fmt.Println("Decompressing data...")
	return decompress(data)
}

// Helper functions (simulated)
func encrypt(data string) string   { return "[encrypted:" + data + "]" }
func decrypt(data string) string   { return strings.TrimSuffix(strings.TrimPrefix(data, "[encrypted:"), "]") }
func compress(data string) string  { return "[compressed:" + data + "]" }
func decompress(data string) string { return strings.TrimSuffix(strings.TrimPrefix(data, "[compressed:"), "]") }

// ===================
// HTTP Handler Example
// ===================

// Handler is an HTTP-like handler
type Handler interface {
	Handle(request string) string
}

// BaseHandler is the concrete component
type BaseHandler struct{}

func (h *BaseHandler) Handle(request string) string {
	return "Response for: " + request
}

// LoggingHandler logs requests
type LoggingHandler struct {
	wrapped Handler
}

func NewLoggingHandler(h Handler) *LoggingHandler {
	return &LoggingHandler{wrapped: h}
}

func (l *LoggingHandler) Handle(request string) string {
	fmt.Printf("[LOG] Request: %s at %s\n", request, time.Now().Format("15:04:05"))
	result := l.wrapped.Handle(request)
	fmt.Printf("[LOG] Response: %s\n", result)
	return result
}

// AuthHandler adds authentication
type AuthHandler struct {
	wrapped Handler
	token   string
}

func NewAuthHandler(h Handler, token string) *AuthHandler {
	return &AuthHandler{wrapped: h, token: token}
}

func (a *AuthHandler) Handle(request string) string {
	if a.token == "" {
		return "401 Unauthorized"
	}
	fmt.Printf("[AUTH] Validating token: %s\n", a.token[:4]+"...")
	return a.wrapped.Handle(request)
}

// CachingHandler adds caching
type CachingHandler struct {
	wrapped Handler
	cache   map[string]string
}

func NewCachingHandler(h Handler) *CachingHandler {
	return &CachingHandler{wrapped: h, cache: make(map[string]string)}
}

func (c *CachingHandler) Handle(request string) string {
	if cached, ok := c.cache[request]; ok {
		fmt.Println("[CACHE] Hit!")
		return cached
	}
	fmt.Println("[CACHE] Miss")
	result := c.wrapped.Handle(request)
	c.cache[request] = result
	return result
}

func main() {
	fmt.Println("=== Decorator Pattern ===")
	fmt.Println("Adds behavior to objects dynamically")
	fmt.Println()

	// ===================
	// Notifier Decorators
	// ===================
	fmt.Println("=== Notifier Decorators ===")

	// Basic notifier
	notifier := &BasicNotifier{}
	fmt.Println(notifier.Send("Hello"))

	// Add SMS
	smsNotifier := NewSMSDecorator(notifier, "+1234567890")
	fmt.Println(smsNotifier.Send("Hello"))

	// Add Email and Slack
	fullNotifier := NewSlackDecorator(
		NewEmailDecorator(
			NewSMSDecorator(notifier, "+1234567890"),
			"user@example.com",
		),
		"#general",
	)
	fmt.Println(fullNotifier.Send("Important message"))

	// ===================
	// Data Source Decorators
	// ===================
	fmt.Println("\n=== Data Source Decorators ===")

	// Basic file source
	source := NewFileDataSource("data.txt")
	source.WriteData("Hello World")
	fmt.Println("Read:", source.ReadData())

	fmt.Println()

	// With encryption
	encryptedSource := NewEncryptionDecorator(NewFileDataSource("encrypted.txt"))
	encryptedSource.WriteData("Secret Data")
	fmt.Println("Read:", encryptedSource.ReadData())

	fmt.Println()

	// With compression and encryption
	fullSource := NewCompressionDecorator(
		NewEncryptionDecorator(
			NewFileDataSource("full.txt"),
		),
	)
	fullSource.WriteData("Compressed and Encrypted")
	fmt.Println("Read:", fullSource.ReadData())

	// ===================
	// HTTP Handler Decorators
	// ===================
	fmt.Println("\n=== HTTP Handler Decorators ===")

	// Base handler
	handler := &BaseHandler{}

	// Add logging, auth, and caching
	decoratedHandler := NewCachingHandler(
		NewAuthHandler(
			NewLoggingHandler(handler),
			"secret-token-123",
		),
	)

	// First request (cache miss)
	fmt.Println("\nFirst request:")
	result := decoratedHandler.Handle("/api/users")
	fmt.Println("Result:", result)

	// Second request (cache hit)
	fmt.Println("\nSecond request (same):")
	result = decoratedHandler.Handle("/api/users")
	fmt.Println("Result:", result)
}
