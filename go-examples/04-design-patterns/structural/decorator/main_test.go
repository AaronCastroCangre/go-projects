package main

import (
	"strings"
	"testing"
)

func TestBasicNotifier(t *testing.T) {
	notifier := &BasicNotifier{}
	result := notifier.Send("Hello")

	if !strings.Contains(result, "Hello") {
		t.Error("result should contain message")
	}
}

func TestSMSDecorator(t *testing.T) {
	notifier := &BasicNotifier{}
	smsNotifier := NewSMSDecorator(notifier, "+1234567890")

	result := smsNotifier.Send("Hello")

	if !strings.Contains(result, "SMS") {
		t.Error("result should contain SMS")
	}

	if !strings.Contains(result, "+1234567890") {
		t.Error("result should contain phone number")
	}
}

func TestEmailDecorator(t *testing.T) {
	notifier := &BasicNotifier{}
	emailNotifier := NewEmailDecorator(notifier, "user@example.com")

	result := emailNotifier.Send("Hello")

	if !strings.Contains(result, "Email") {
		t.Error("result should contain Email")
	}

	if !strings.Contains(result, "user@example.com") {
		t.Error("result should contain email address")
	}
}

func TestSlackDecorator(t *testing.T) {
	notifier := &BasicNotifier{}
	slackNotifier := NewSlackDecorator(notifier, "#general")

	result := slackNotifier.Send("Hello")

	if !strings.Contains(result, "Slack") {
		t.Error("result should contain Slack")
	}

	if !strings.Contains(result, "#general") {
		t.Error("result should contain channel")
	}
}

func TestStackedDecorators(t *testing.T) {
	notifier := &BasicNotifier{}

	fullNotifier := NewSlackDecorator(
		NewEmailDecorator(
			NewSMSDecorator(notifier, "+1234567890"),
			"user@example.com",
		),
		"#general",
	)

	result := fullNotifier.Send("Hello")

	if !strings.Contains(result, "SMS") {
		t.Error("result should contain SMS")
	}

	if !strings.Contains(result, "Email") {
		t.Error("result should contain Email")
	}

	if !strings.Contains(result, "Slack") {
		t.Error("result should contain Slack")
	}
}

func TestFileDataSource(t *testing.T) {
	source := NewFileDataSource("test.txt")

	source.WriteData("Hello World")
	result := source.ReadData()

	if result != "Hello World" {
		t.Errorf("ReadData() = %q; want 'Hello World'", result)
	}
}

func TestEncryptionDecorator(t *testing.T) {
	source := NewFileDataSource("test.txt")
	encrypted := NewEncryptionDecorator(source)

	encrypted.WriteData("Secret")
	result := encrypted.ReadData()

	if result != "Secret" {
		t.Errorf("ReadData() = %q; want 'Secret'", result)
	}
}

func TestCompressionDecorator(t *testing.T) {
	source := NewFileDataSource("test.txt")
	compressed := NewCompressionDecorator(source)

	compressed.WriteData("Data")
	result := compressed.ReadData()

	if result != "Data" {
		t.Errorf("ReadData() = %q; want 'Data'", result)
	}
}

func TestStackedDataDecorators(t *testing.T) {
	source := NewFileDataSource("test.txt")
	decorated := NewCompressionDecorator(NewEncryptionDecorator(source))

	decorated.WriteData("Secret Data")
	result := decorated.ReadData()

	if result != "Secret Data" {
		t.Errorf("ReadData() = %q; want 'Secret Data'", result)
	}
}

func TestBaseHandler(t *testing.T) {
	handler := &BaseHandler{}
	result := handler.Handle("/api/test")

	if !strings.Contains(result, "/api/test") {
		t.Error("result should contain request")
	}
}

func TestLoggingHandler(t *testing.T) {
	handler := &BaseHandler{}
	logged := NewLoggingHandler(handler)

	result := logged.Handle("/api/test")

	if result == "" {
		t.Error("result should not be empty")
	}
}

func TestAuthHandler(t *testing.T) {
	handler := &BaseHandler{}

	// With valid token
	authed := NewAuthHandler(handler, "secret-token")
	result := authed.Handle("/api/test")
	if strings.Contains(result, "401") {
		t.Error("should not return 401 with valid token")
	}

	// Without token
	noAuth := NewAuthHandler(handler, "")
	result = noAuth.Handle("/api/test")
	if !strings.Contains(result, "401") {
		t.Error("should return 401 without token")
	}
}

func TestCachingHandler(t *testing.T) {
	handler := &BaseHandler{}
	cached := NewCachingHandler(handler)

	// First request - cache miss
	result1 := cached.Handle("/api/test")

	// Second request - cache hit
	result2 := cached.Handle("/api/test")

	if result1 != result2 {
		t.Error("cached results should be the same")
	}
}

func TestEncryptDecrypt(t *testing.T) {
	original := "test data"
	encrypted := encrypt(original)
	decrypted := decrypt(encrypted)

	if decrypted != original {
		t.Errorf("decrypt(encrypt(%q)) = %q", original, decrypted)
	}
}

func TestCompressDecompress(t *testing.T) {
	original := "test data"
	compressed := compress(original)
	decompressed := decompress(compressed)

	if decompressed != original {
		t.Errorf("decompress(compress(%q)) = %q", original, decompressed)
	}
}

// Benchmark

func BenchmarkBasicNotifier(b *testing.B) {
	notifier := &BasicNotifier{}

	for i := 0; i < b.N; i++ {
		notifier.Send("Hello")
	}
}

func BenchmarkStackedDecorators(b *testing.B) {
	notifier := NewSlackDecorator(
		NewEmailDecorator(
			NewSMSDecorator(&BasicNotifier{}, "+1234567890"),
			"user@example.com",
		),
		"#general",
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		notifier.Send("Hello")
	}
}

func BenchmarkCachingHandler(b *testing.B) {
	handler := NewCachingHandler(&BaseHandler{})

	// Prime the cache
	handler.Handle("/api/test")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		handler.Handle("/api/test")
	}
}
