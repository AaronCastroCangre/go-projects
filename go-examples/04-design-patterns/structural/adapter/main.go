// Package main demonstrates the Adapter pattern
// Adapter converts one interface to another expected by clients
package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
)

// ===================
// Target Interface
// ===================

// MediaPlayer is the target interface clients expect
type MediaPlayer interface {
	Play(filename string) string
}

// ===================
// Adaptee Classes
// ===================

// VLCPlayer is a third-party player with different interface
type VLCPlayer struct{}

func (v *VLCPlayer) PlayVLC(filename string) string {
	return fmt.Sprintf("VLC playing: %s", filename)
}

// MP4Player is another third-party player
type MP4Player struct{}

func (m *MP4Player) PlayMP4(filename string) string {
	return fmt.Sprintf("MP4 playing: %s", filename)
}

// ===================
// Adapters
// ===================

// VLCAdapter adapts VLCPlayer to MediaPlayer interface
type VLCAdapter struct {
	vlcPlayer *VLCPlayer
}

func NewVLCAdapter() *VLCAdapter {
	return &VLCAdapter{vlcPlayer: &VLCPlayer{}}
}

func (a *VLCAdapter) Play(filename string) string {
	return a.vlcPlayer.PlayVLC(filename)
}

// MP4Adapter adapts MP4Player to MediaPlayer interface
type MP4Adapter struct {
	mp4Player *MP4Player
}

func NewMP4Adapter() *MP4Adapter {
	return &MP4Adapter{mp4Player: &MP4Player{}}
}

func (a *MP4Adapter) Play(filename string) string {
	return a.mp4Player.PlayMP4(filename)
}

// AudioPlayer uses MediaPlayer interface
type AudioPlayer struct {
	player MediaPlayer
}

func NewAudioPlayer(player MediaPlayer) *AudioPlayer {
	return &AudioPlayer{player: player}
}

func (a *AudioPlayer) Play(filename string) string {
	return a.player.Play(filename)
}

// ===================
// Data Format Adapter
// ===================

// DataProcessor expects JSON input
type DataProcessor interface {
	Process(jsonData string) (map[string]interface{}, error)
}

// JSONProcessor processes JSON natively
type JSONProcessor struct{}

func (j *JSONProcessor) Process(jsonData string) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := json.Unmarshal([]byte(jsonData), &result)
	return result, err
}

// XMLData represents an XML source
type XMLData struct {
	XMLName xml.Name `xml:"data"`
	Items   []Item   `xml:"item"`
}

type Item struct {
	Key   string `xml:"key,attr"`
	Value string `xml:",chardata"`
}

// XMLToJSONAdapter adapts XML to JSON format
type XMLToJSONAdapter struct{}

func (a *XMLToJSONAdapter) Process(xmlData string) (map[string]interface{}, error) {
	var data XMLData
	if err := xml.Unmarshal([]byte(xmlData), &data); err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for _, item := range data.Items {
		result[item.Key] = item.Value
	}
	return result, nil
}

// ===================
// Logger Adapter
// ===================

// Logger is the target interface
type Logger interface {
	Log(level, message string)
}

// OldLogger is a legacy logger with different interface
type OldLogger struct {
	prefix string
}

func NewOldLogger(prefix string) *OldLogger {
	return &OldLogger{prefix: prefix}
}

func (o *OldLogger) LogMessage(msg string) string {
	return fmt.Sprintf("[%s] %s", o.prefix, msg)
}

func (o *OldLogger) LogError(msg string) string {
	return fmt.Sprintf("[%s ERROR] %s", o.prefix, msg)
}

func (o *OldLogger) LogDebug(msg string) string {
	return fmt.Sprintf("[%s DEBUG] %s", o.prefix, msg)
}

// LoggerAdapter adapts OldLogger to Logger interface
type LoggerAdapter struct {
	oldLogger *OldLogger
	output    []string
}

func NewLoggerAdapter(prefix string) *LoggerAdapter {
	return &LoggerAdapter{
		oldLogger: NewOldLogger(prefix),
		output:    []string{},
	}
}

func (a *LoggerAdapter) Log(level, message string) {
	var result string
	switch strings.ToLower(level) {
	case "error":
		result = a.oldLogger.LogError(message)
	case "debug":
		result = a.oldLogger.LogDebug(message)
	default:
		result = a.oldLogger.LogMessage(message)
	}
	a.output = append(a.output, result)
	fmt.Println(result)
}

func (a *LoggerAdapter) GetOutput() []string {
	return a.output
}

// ===================
// Payment Gateway Adapter
// ===================

// PaymentGateway is the target interface
type PaymentGateway interface {
	Pay(amount float64, currency string) PaymentResult
}

// PaymentResult represents payment outcome
type PaymentResult struct {
	Success       bool
	TransactionID string
	Message       string
}

// StripeAPI is a third-party payment API
type StripeAPI struct{}

func (s *StripeAPI) CreateCharge(amountCents int64, curr string) (string, error) {
	return fmt.Sprintf("stripe_ch_%d", amountCents), nil
}

// PayPalAPI is another third-party payment API
type PayPalAPI struct{}

func (p *PayPalAPI) MakePayment(amount float64, currencyCode string) map[string]string {
	return map[string]string{
		"id":     fmt.Sprintf("paypal_%f", amount),
		"status": "completed",
	}
}

// StripeAdapter adapts StripeAPI to PaymentGateway
type StripeAdapter struct {
	stripe *StripeAPI
}

func NewStripeAdapter() *StripeAdapter {
	return &StripeAdapter{stripe: &StripeAPI{}}
}

func (a *StripeAdapter) Pay(amount float64, currency string) PaymentResult {
	amountCents := int64(amount * 100)
	txID, err := a.stripe.CreateCharge(amountCents, currency)
	if err != nil {
		return PaymentResult{Success: false, Message: err.Error()}
	}
	return PaymentResult{
		Success:       true,
		TransactionID: txID,
		Message:       "Payment successful via Stripe",
	}
}

// PayPalAdapter adapts PayPalAPI to PaymentGateway
type PayPalAdapter struct {
	paypal *PayPalAPI
}

func NewPayPalAdapter() *PayPalAdapter {
	return &PayPalAdapter{paypal: &PayPalAPI{}}
}

func (a *PayPalAdapter) Pay(amount float64, currency string) PaymentResult {
	result := a.paypal.MakePayment(amount, currency)
	return PaymentResult{
		Success:       result["status"] == "completed",
		TransactionID: result["id"],
		Message:       "Payment successful via PayPal",
	}
}

// ===================
// Database Adapter
// ===================

// Database is the target interface
type Database interface {
	Query(sql string) []map[string]interface{}
	Execute(sql string) int
}

// MongoClient is a NoSQL database with different interface
type MongoClient struct {
	collections map[string][]map[string]interface{}
}

func NewMongoClient() *MongoClient {
	return &MongoClient{
		collections: make(map[string][]map[string]interface{}),
	}
}

func (m *MongoClient) Find(collection string, filter map[string]interface{}) []map[string]interface{} {
	if docs, ok := m.collections[collection]; ok {
		return docs
	}
	return []map[string]interface{}{}
}

func (m *MongoClient) Insert(collection string, doc map[string]interface{}) bool {
	m.collections[collection] = append(m.collections[collection], doc)
	return true
}

// MongoAdapter adapts MongoClient to Database interface
type MongoAdapter struct {
	mongo      *MongoClient
	collection string
}

func NewMongoAdapter(collection string) *MongoAdapter {
	return &MongoAdapter{
		mongo:      NewMongoClient(),
		collection: collection,
	}
}

func (a *MongoAdapter) Query(sql string) []map[string]interface{} {
	// Simple SQL to MongoDB translation
	return a.mongo.Find(a.collection, nil)
}

func (a *MongoAdapter) Execute(sql string) int {
	// Simple insert
	a.mongo.Insert(a.collection, map[string]interface{}{"data": sql})
	return 1
}

func main() {
	fmt.Println("=== Adapter Pattern ===")
	fmt.Println("Convert interface to another expected by clients")
	fmt.Println()

	// ===================
	// Media Player Adapter
	// ===================
	fmt.Println("=== Media Player Adapter ===")

	vlcPlayer := NewAudioPlayer(NewVLCAdapter())
	mp4Player := NewAudioPlayer(NewMP4Adapter())

	fmt.Println(vlcPlayer.Play("movie.vlc"))
	fmt.Println(mp4Player.Play("video.mp4"))

	// ===================
	// Data Format Adapter
	// ===================
	fmt.Println("\n=== Data Format Adapter ===")

	jsonProcessor := &JSONProcessor{}
	xmlAdapter := &XMLToJSONAdapter{}

	jsonData := `{"name": "John", "age": "30"}`
	xmlData := `<data><item key="name">Jane</item><item key="age">25</item></data>`

	result1, _ := jsonProcessor.Process(jsonData)
	result2, _ := xmlAdapter.Process(xmlData)

	fmt.Printf("JSON processed: %v\n", result1)
	fmt.Printf("XML adapted: %v\n", result2)

	// ===================
	// Logger Adapter
	// ===================
	fmt.Println("\n=== Logger Adapter ===")

	logger := NewLoggerAdapter("APP")
	logger.Log("info", "Application started")
	logger.Log("error", "Something went wrong")
	logger.Log("debug", "Debug information")

	// ===================
	// Payment Gateway Adapter
	// ===================
	fmt.Println("\n=== Payment Gateway Adapter ===")

	stripeGateway := NewStripeAdapter()
	paypalGateway := NewPayPalAdapter()

	result := stripeGateway.Pay(99.99, "USD")
	fmt.Printf("Stripe: %+v\n", result)

	result = paypalGateway.Pay(49.99, "USD")
	fmt.Printf("PayPal: %+v\n", result)

	// ===================
	// Database Adapter
	// ===================
	fmt.Println("\n=== Database Adapter ===")

	db := NewMongoAdapter("users")
	affected := db.Execute("INSERT INTO users VALUES ('test')")
	fmt.Printf("Rows affected: %d\n", affected)

	results := db.Query("SELECT * FROM users")
	fmt.Printf("Query results: %v\n", results)
}
