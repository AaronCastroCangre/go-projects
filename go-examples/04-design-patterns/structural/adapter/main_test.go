package main

import (
	"strings"
	"testing"
)

func TestVLCAdapter(t *testing.T) {
	adapter := NewVLCAdapter()
	result := adapter.Play("movie.vlc")

	if !strings.Contains(result, "VLC") {
		t.Error("result should contain VLC")
	}

	if !strings.Contains(result, "movie.vlc") {
		t.Error("result should contain filename")
	}
}

func TestMP4Adapter(t *testing.T) {
	adapter := NewMP4Adapter()
	result := adapter.Play("video.mp4")

	if !strings.Contains(result, "MP4") {
		t.Error("result should contain MP4")
	}

	if !strings.Contains(result, "video.mp4") {
		t.Error("result should contain filename")
	}
}

func TestAudioPlayer(t *testing.T) {
	vlcPlayer := NewAudioPlayer(NewVLCAdapter())
	mp4Player := NewAudioPlayer(NewMP4Adapter())

	vlcResult := vlcPlayer.Play("test.vlc")
	mp4Result := mp4Player.Play("test.mp4")

	if !strings.Contains(vlcResult, "VLC") {
		t.Error("VLC player should use VLC adapter")
	}

	if !strings.Contains(mp4Result, "MP4") {
		t.Error("MP4 player should use MP4 adapter")
	}
}

func TestJSONProcessor(t *testing.T) {
	processor := &JSONProcessor{}

	result, err := processor.Process(`{"name": "John", "age": 30}`)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result["name"] != "John" {
		t.Errorf("name = %v; want John", result["name"])
	}
}

func TestJSONProcessorInvalidJSON(t *testing.T) {
	processor := &JSONProcessor{}

	_, err := processor.Process("invalid json")

	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestXMLToJSONAdapter(t *testing.T) {
	adapter := &XMLToJSONAdapter{}

	xmlData := `<data><item key="name">Jane</item><item key="city">NYC</item></data>`
	result, err := adapter.Process(xmlData)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result["name"] != "Jane" {
		t.Errorf("name = %v; want Jane", result["name"])
	}

	if result["city"] != "NYC" {
		t.Errorf("city = %v; want NYC", result["city"])
	}
}

func TestXMLToJSONAdapterInvalidXML(t *testing.T) {
	adapter := &XMLToJSONAdapter{}

	_, err := adapter.Process("invalid xml")

	if err == nil {
		t.Error("expected error for invalid XML")
	}
}

func TestLoggerAdapter(t *testing.T) {
	adapter := NewLoggerAdapter("TEST")

	adapter.Log("info", "test message")

	output := adapter.GetOutput()
	if len(output) != 1 {
		t.Fatalf("expected 1 output, got %d", len(output))
	}

	if !strings.Contains(output[0], "TEST") {
		t.Error("output should contain prefix")
	}

	if !strings.Contains(output[0], "test message") {
		t.Error("output should contain message")
	}
}

func TestLoggerAdapterLevels(t *testing.T) {
	adapter := NewLoggerAdapter("APP")

	adapter.Log("error", "error message")
	adapter.Log("debug", "debug message")
	adapter.Log("info", "info message")

	output := adapter.GetOutput()
	if len(output) != 3 {
		t.Fatalf("expected 3 outputs, got %d", len(output))
	}

	if !strings.Contains(output[0], "ERROR") {
		t.Error("error message should contain ERROR")
	}

	if !strings.Contains(output[1], "DEBUG") {
		t.Error("debug message should contain DEBUG")
	}
}

func TestStripeAdapter(t *testing.T) {
	adapter := NewStripeAdapter()

	result := adapter.Pay(99.99, "USD")

	if !result.Success {
		t.Error("payment should be successful")
	}

	if result.TransactionID == "" {
		t.Error("should have transaction ID")
	}

	if !strings.Contains(result.TransactionID, "stripe") {
		t.Error("transaction ID should contain stripe")
	}
}

func TestPayPalAdapter(t *testing.T) {
	adapter := NewPayPalAdapter()

	result := adapter.Pay(49.99, "USD")

	if !result.Success {
		t.Error("payment should be successful")
	}

	if result.TransactionID == "" {
		t.Error("should have transaction ID")
	}

	if !strings.Contains(result.TransactionID, "paypal") {
		t.Error("transaction ID should contain paypal")
	}
}

func TestPaymentGatewayInterface(t *testing.T) {
	gateways := []PaymentGateway{
		NewStripeAdapter(),
		NewPayPalAdapter(),
	}

	for _, gateway := range gateways {
		result := gateway.Pay(10.00, "USD")
		if !result.Success {
			t.Errorf("payment should succeed for %T", gateway)
		}
	}
}

func TestMongoAdapter(t *testing.T) {
	adapter := NewMongoAdapter("users")

	// Execute an insert
	affected := adapter.Execute("INSERT INTO users VALUES ('test')")
	if affected != 1 {
		t.Errorf("Execute = %d; want 1", affected)
	}

	// Query should return inserted data
	results := adapter.Query("SELECT * FROM users")
	if len(results) != 1 {
		t.Errorf("Query returned %d results; want 1", len(results))
	}
}

func TestMongoClientFind(t *testing.T) {
	client := NewMongoClient()

	// Empty collection
	results := client.Find("users", nil)
	if len(results) != 0 {
		t.Error("empty collection should return empty results")
	}

	// Insert and find
	client.Insert("users", map[string]interface{}{"name": "John"})
	results = client.Find("users", nil)
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestMongoClientInsert(t *testing.T) {
	client := NewMongoClient()

	success := client.Insert("users", map[string]interface{}{"name": "John"})

	if !success {
		t.Error("Insert should return true")
	}

	// Verify insertion
	docs := client.collections["users"]
	if len(docs) != 1 {
		t.Errorf("expected 1 document, got %d", len(docs))
	}
}

func TestOldLogger(t *testing.T) {
	logger := NewOldLogger("TEST")

	msg := logger.LogMessage("test")
	if !strings.Contains(msg, "TEST") {
		t.Error("message should contain prefix")
	}

	errMsg := logger.LogError("error")
	if !strings.Contains(errMsg, "ERROR") {
		t.Error("error message should contain ERROR")
	}

	debugMsg := logger.LogDebug("debug")
	if !strings.Contains(debugMsg, "DEBUG") {
		t.Error("debug message should contain DEBUG")
	}
}

// Benchmark

func BenchmarkVLCAdapter(b *testing.B) {
	adapter := NewVLCAdapter()

	for i := 0; i < b.N; i++ {
		adapter.Play("test.vlc")
	}
}

func BenchmarkStripeAdapter(b *testing.B) {
	adapter := NewStripeAdapter()

	for i := 0; i < b.N; i++ {
		adapter.Pay(99.99, "USD")
	}
}

func BenchmarkJSONProcessor(b *testing.B) {
	processor := &JSONProcessor{}
	jsonData := `{"name": "John", "age": 30}`

	for i := 0; i < b.N; i++ {
		processor.Process(jsonData)
	}
}

func BenchmarkXMLToJSONAdapter(b *testing.B) {
	adapter := &XMLToJSONAdapter{}
	xmlData := `<data><item key="name">Jane</item><item key="age">25</item></data>`

	for i := 0; i < b.N; i++ {
		adapter.Process(xmlData)
	}
}
