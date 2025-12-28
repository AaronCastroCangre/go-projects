package main

import (
	"testing"
)

func TestEventBusSubscribe(t *testing.T) {
	bus := NewEventBus()
	observer := NewLogObserver("test-1")

	bus.Subscribe(observer)

	if len(bus.observers) != 1 {
		t.Errorf("expected 1 observer, got %d", len(bus.observers))
	}
}

func TestEventBusUnsubscribe(t *testing.T) {
	bus := NewEventBus()
	observer := NewLogObserver("test-1")

	bus.Subscribe(observer)
	bus.Unsubscribe(observer)

	if len(bus.observers) != 0 {
		t.Errorf("expected 0 observers, got %d", len(bus.observers))
	}
}

func TestEventBusNotify(t *testing.T) {
	bus := NewEventBus()

	// Create a test observer that tracks calls
	called := false
	observer := &testObserver{
		id: "test",
		onUpdate: func(e Event) {
			called = true
		},
	}

	bus.Subscribe(observer)
	bus.Notify(Event{Type: "test.event", Payload: "data"})

	if !called {
		t.Error("observer should have been called")
	}
}

// testObserver is a mock observer for testing
type testObserver struct {
	id       string
	onUpdate func(Event)
}

func (t *testObserver) GetID() string     { return t.id }
func (t *testObserver) Update(e Event) {
	if t.onUpdate != nil {
		t.onUpdate(e)
	}
}

func TestEmailObserver(t *testing.T) {
	observer := NewEmailObserver("email-1", "test@example.com")

	if observer.GetID() != "email-1" {
		t.Errorf("GetID() = %q; want email-1", observer.GetID())
	}

	// Just verify no panic
	observer.Update(Event{Type: "test", Payload: "data"})
}

func TestLogObserver(t *testing.T) {
	observer := NewLogObserver("log-1")

	if observer.GetID() != "log-1" {
		t.Errorf("GetID() = %q; want log-1", observer.GetID())
	}

	observer.Update(Event{Type: "test", Payload: "data"})
}

func TestMetricsObserver(t *testing.T) {
	observer := NewMetricsObserver("metrics-1")

	observer.Update(Event{Type: "event1", Payload: nil})
	observer.Update(Event{Type: "event2", Payload: nil})
	observer.Update(Event{Type: "event3", Payload: nil})

	if observer.eventCount != 3 {
		t.Errorf("eventCount = %d; want 3", observer.eventCount)
	}
}

func TestSlackObserver(t *testing.T) {
	observer := NewSlackObserver("slack-1", "#general")

	if observer.GetID() != "slack-1" {
		t.Errorf("GetID() = %q; want slack-1", observer.GetID())
	}

	if observer.channel != "#general" {
		t.Errorf("channel = %q; want #general", observer.channel)
	}
}

func TestTypedEventBusSubscribeTo(t *testing.T) {
	bus := NewTypedEventBus()

	bus.SubscribeTo("user.created", NewLogObserver("log-1"))
	bus.SubscribeTo("user.created", NewLogObserver("log-2"))
	bus.SubscribeTo("order.placed", NewLogObserver("log-3"))

	if len(bus.observers["user.created"]) != 2 {
		t.Errorf("expected 2 observers for user.created, got %d", len(bus.observers["user.created"]))
	}

	if len(bus.observers["order.placed"]) != 1 {
		t.Errorf("expected 1 observer for order.placed, got %d", len(bus.observers["order.placed"]))
	}
}

func TestTypedEventBusNotify(t *testing.T) {
	bus := NewTypedEventBus()

	userCreatedCalled := false
	orderPlacedCalled := false

	bus.SubscribeTo("user.created", &testObserver{
		id: "test-1",
		onUpdate: func(e Event) {
			userCreatedCalled = true
		},
	})

	bus.SubscribeTo("order.placed", &testObserver{
		id: "test-2",
		onUpdate: func(e Event) {
			orderPlacedCalled = true
		},
	})

	bus.Notify(Event{Type: "user.created", Payload: nil})

	if !userCreatedCalled {
		t.Error("user.created observer should have been called")
	}

	if orderPlacedCalled {
		t.Error("order.placed observer should not have been called")
	}
}

func TestStockPrice(t *testing.T) {
	stock := NewStockPrice("TEST", 100.00)

	priceChanges := []struct {
		oldPrice float64
		newPrice float64
	}{}

	trader := &testTrader{
		id: "t1",
		onPriceChange: func(symbol string, old, new float64) {
			priceChanges = append(priceChanges, struct {
				oldPrice float64
				newPrice float64
			}{old, new})
		},
	}

	stock.Subscribe(trader)
	stock.SetPrice(110.00)
	stock.SetPrice(105.00)

	if len(priceChanges) != 2 {
		t.Errorf("expected 2 price changes, got %d", len(priceChanges))
	}

	if priceChanges[0].oldPrice != 100.00 || priceChanges[0].newPrice != 110.00 {
		t.Error("first price change incorrect")
	}
}

type testTrader struct {
	id            string
	onPriceChange func(string, float64, float64)
}

func (t *testTrader) GetID() string { return t.id }
func (t *testTrader) OnPriceChange(symbol string, old, new float64) {
	if t.onPriceChange != nil {
		t.onPriceChange(symbol, old, new)
	}
}

func TestTrader(t *testing.T) {
	trader := NewTrader("t1", "Alice")

	if trader.GetID() != "t1" {
		t.Errorf("GetID() = %q; want t1", trader.GetID())
	}

	// Just verify no panic
	trader.OnPriceChange("AAPL", 100.00, 110.00)
}

func TestMultipleObservers(t *testing.T) {
	bus := NewEventBus()

	callCounts := make(map[string]int)

	for i := 0; i < 5; i++ {
		id := string(rune('a' + i))
		bus.Subscribe(&testObserver{
			id: id,
			onUpdate: func(e Event) {
				callCounts[id]++
			},
		})
	}

	bus.Notify(Event{Type: "test", Payload: nil})

	if len(callCounts) != 5 {
		t.Errorf("expected 5 observers called, got %d", len(callCounts))
	}
}

// Benchmark

func BenchmarkEventBusNotify(b *testing.B) {
	bus := NewEventBus()

	for i := 0; i < 10; i++ {
		bus.Subscribe(&testObserver{id: string(rune('a' + i))})
	}

	event := Event{Type: "test", Payload: nil}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Notify(event)
	}
}

func BenchmarkTypedEventBusNotify(b *testing.B) {
	bus := NewTypedEventBus()

	for i := 0; i < 10; i++ {
		bus.SubscribeTo("test.event", &testObserver{id: string(rune('a' + i))})
	}

	event := Event{Type: "test.event", Payload: nil}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		bus.Notify(event)
	}
}
