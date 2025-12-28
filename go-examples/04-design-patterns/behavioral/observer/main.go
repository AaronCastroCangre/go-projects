// Package main demonstrates the Observer pattern
// Observer defines a one-to-many dependency between objects
package main

import (
	"fmt"
	"sync"
)

// ===================
// Observer Interface
// ===================

// Observer interface that all observers must implement
type Observer interface {
	Update(event Event)
	GetID() string
}

// Event represents an event with data
type Event struct {
	Type    string
	Payload interface{}
}

// ===================
// Subject Interface
// ===================

// Subject manages observers and notifies them
type Subject interface {
	Subscribe(observer Observer)
	Unsubscribe(observer Observer)
	Notify(event Event)
}

// ===================
// Concrete Subject
// ===================

// EventBus is a concrete subject
type EventBus struct {
	observers map[string]Observer
	mu        sync.RWMutex
}

// NewEventBus creates a new event bus
func NewEventBus() *EventBus {
	return &EventBus{
		observers: make(map[string]Observer),
	}
}

// Subscribe adds an observer
func (e *EventBus) Subscribe(observer Observer) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.observers[observer.GetID()] = observer
	fmt.Printf("Observer %s subscribed\n", observer.GetID())
}

// Unsubscribe removes an observer
func (e *EventBus) Unsubscribe(observer Observer) {
	e.mu.Lock()
	defer e.mu.Unlock()
	delete(e.observers, observer.GetID())
	fmt.Printf("Observer %s unsubscribed\n", observer.GetID())
}

// Notify sends event to all observers
func (e *EventBus) Notify(event Event) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	fmt.Printf("Notifying %d observers of event: %s\n", len(e.observers), event.Type)

	for _, observer := range e.observers {
		observer.Update(event)
	}
}

// ===================
// Concrete Observers
// ===================

// EmailObserver sends emails on events
type EmailObserver struct {
	id    string
	email string
}

func NewEmailObserver(id, email string) *EmailObserver {
	return &EmailObserver{id: id, email: email}
}

func (e *EmailObserver) GetID() string { return e.id }

func (e *EmailObserver) Update(event Event) {
	fmt.Printf("[Email] Sending to %s: %s - %v\n", e.email, event.Type, event.Payload)
}

// LogObserver logs events
type LogObserver struct {
	id string
}

func NewLogObserver(id string) *LogObserver {
	return &LogObserver{id: id}
}

func (l *LogObserver) GetID() string { return l.id }

func (l *LogObserver) Update(event Event) {
	fmt.Printf("[Log] Event: %s, Data: %v\n", event.Type, event.Payload)
}

// MetricsObserver collects metrics
type MetricsObserver struct {
	id       string
	eventCount int
}

func NewMetricsObserver(id string) *MetricsObserver {
	return &MetricsObserver{id: id}
}

func (m *MetricsObserver) GetID() string { return m.id }

func (m *MetricsObserver) Update(event Event) {
	m.eventCount++
	fmt.Printf("[Metrics] Event %s counted. Total: %d\n", event.Type, m.eventCount)
}

// SlackObserver sends Slack notifications
type SlackObserver struct {
	id      string
	channel string
}

func NewSlackObserver(id, channel string) *SlackObserver {
	return &SlackObserver{id: id, channel: channel}
}

func (s *SlackObserver) GetID() string { return s.id }

func (s *SlackObserver) Update(event Event) {
	fmt.Printf("[Slack] Posting to %s: %s\n", s.channel, event.Type)
}

// ===================
// Event-Specific Subject
// ===================

// TypedEventBus supports subscribing to specific event types
type TypedEventBus struct {
	observers map[string]map[string]Observer // eventType -> observerID -> Observer
	mu        sync.RWMutex
}

// NewTypedEventBus creates a new typed event bus
func NewTypedEventBus() *TypedEventBus {
	return &TypedEventBus{
		observers: make(map[string]map[string]Observer),
	}
}

// SubscribeTo subscribes to a specific event type
func (t *TypedEventBus) SubscribeTo(eventType string, observer Observer) {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.observers[eventType] == nil {
		t.observers[eventType] = make(map[string]Observer)
	}
	t.observers[eventType][observer.GetID()] = observer
	fmt.Printf("Observer %s subscribed to %s\n", observer.GetID(), eventType)
}

// Notify sends event to observers subscribed to that event type
func (t *TypedEventBus) Notify(event Event) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	if observers, ok := t.observers[event.Type]; ok {
		fmt.Printf("Notifying %d observers of %s\n", len(observers), event.Type)
		for _, observer := range observers {
			observer.Update(event)
		}
	}
}

// ===================
// Stock Price Example
// ===================

// StockPrice is a subject that tracks stock prices
type StockPrice struct {
	symbol    string
	price     float64
	observers map[string]StockObserver
	mu        sync.RWMutex
}

// StockObserver observes stock price changes
type StockObserver interface {
	OnPriceChange(symbol string, oldPrice, newPrice float64)
	GetID() string
}

// NewStockPrice creates a new stock price tracker
func NewStockPrice(symbol string, initialPrice float64) *StockPrice {
	return &StockPrice{
		symbol:    symbol,
		price:     initialPrice,
		observers: make(map[string]StockObserver),
	}
}

// Subscribe adds a stock observer
func (s *StockPrice) Subscribe(observer StockObserver) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.observers[observer.GetID()] = observer
}

// SetPrice updates the price and notifies observers
func (s *StockPrice) SetPrice(newPrice float64) {
	s.mu.Lock()
	oldPrice := s.price
	s.price = newPrice
	observers := make([]StockObserver, 0, len(s.observers))
	for _, o := range s.observers {
		observers = append(observers, o)
	}
	s.mu.Unlock()

	for _, observer := range observers {
		observer.OnPriceChange(s.symbol, oldPrice, newPrice)
	}
}

// Trader is a stock observer
type Trader struct {
	id   string
	name string
}

func NewTrader(id, name string) *Trader {
	return &Trader{id: id, name: name}
}

func (t *Trader) GetID() string { return t.id }

func (t *Trader) OnPriceChange(symbol string, oldPrice, newPrice float64) {
	change := ((newPrice - oldPrice) / oldPrice) * 100
	direction := "up"
	if change < 0 {
		direction = "down"
	}
	fmt.Printf("[Trader %s] %s is %s %.2f%% ($%.2f -> $%.2f)\n",
		t.name, symbol, direction, change, oldPrice, newPrice)
}

func main() {
	fmt.Println("=== Observer Pattern ===")
	fmt.Println("One-to-many dependency between objects")
	fmt.Println()

	// ===================
	// Basic Event Bus
	// ===================
	fmt.Println("=== Basic Event Bus ===")

	bus := NewEventBus()

	// Create observers
	emailObserver := NewEmailObserver("email-1", "user@example.com")
	logObserver := NewLogObserver("log-1")
	metricsObserver := NewMetricsObserver("metrics-1")

	// Subscribe
	bus.Subscribe(emailObserver)
	bus.Subscribe(logObserver)
	bus.Subscribe(metricsObserver)

	// Notify
	fmt.Println()
	bus.Notify(Event{Type: "user.created", Payload: map[string]string{"name": "John"}})

	fmt.Println()
	bus.Notify(Event{Type: "order.placed", Payload: map[string]interface{}{"id": 123, "amount": 99.99}})

	// Unsubscribe
	fmt.Println()
	bus.Unsubscribe(emailObserver)

	fmt.Println()
	bus.Notify(Event{Type: "user.updated", Payload: "data"})

	// ===================
	// Typed Event Bus
	// ===================
	fmt.Println("\n=== Typed Event Bus ===")

	typedBus := NewTypedEventBus()

	// Subscribe to specific events
	typedBus.SubscribeTo("user.created", NewEmailObserver("email-2", "admin@example.com"))
	typedBus.SubscribeTo("user.created", NewSlackObserver("slack-1", "#users"))
	typedBus.SubscribeTo("order.placed", NewLogObserver("log-2"))

	fmt.Println()
	typedBus.Notify(Event{Type: "user.created", Payload: "Alice"})

	fmt.Println()
	typedBus.Notify(Event{Type: "order.placed", Payload: "Order 456"})

	fmt.Println()
	typedBus.Notify(Event{Type: "other.event", Payload: "ignored"}) // No subscribers

	// ===================
	// Stock Price Example
	// ===================
	fmt.Println("\n=== Stock Price Observer ===")

	appleStock := NewStockPrice("AAPL", 150.00)

	trader1 := NewTrader("t1", "Alice")
	trader2 := NewTrader("t2", "Bob")

	appleStock.Subscribe(trader1)
	appleStock.Subscribe(trader2)

	appleStock.SetPrice(155.00)
	appleStock.SetPrice(148.50)
	appleStock.SetPrice(160.00)
}
