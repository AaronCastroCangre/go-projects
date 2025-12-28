package main

import (
	"testing"
)

func TestVehicleFactory(t *testing.T) {
	tests := []struct {
		vehicleType string
		expected    string
		shouldBeNil bool
	}{
		{"car", "Car", false},
		{"motorcycle", "Motorcycle", false},
		{"truck", "Truck", false},
		{"unknown", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.vehicleType, func(t *testing.T) {
			vehicle := VehicleFactory(tt.vehicleType)

			if tt.shouldBeNil {
				if vehicle != nil {
					t.Errorf("expected nil for unknown type")
				}
			} else {
				if vehicle == nil {
					t.Errorf("expected non-nil vehicle")
				}
				if vehicle.GetType() != tt.expected {
					t.Errorf("GetType() = %q; want %q", vehicle.GetType(), tt.expected)
				}
			}
		})
	}
}

func TestVehicleDrive(t *testing.T) {
	car := VehicleFactory("car")
	result := car.Drive()

	if result == "" {
		t.Error("Drive() should return non-empty string")
	}
}

func TestDocumentFactory(t *testing.T) {
	factory := NewDocumentFactory()

	factory.Register("pdf", func(name string) Document { return &PDFDocument{name: name} })
	factory.Register("word", func(name string) Document { return &WordDocument{name: name} })

	pdf := factory.Create("pdf", "test")
	if pdf == nil {
		t.Error("expected non-nil PDF document")
	}

	if pdf.GetExtension() != ".pdf" {
		t.Errorf("extension = %q; want .pdf", pdf.GetExtension())
	}

	word := factory.Create("word", "test")
	if word.GetExtension() != ".docx" {
		t.Errorf("extension = %q; want .docx", word.GetExtension())
	}
}

func TestDocumentFactoryUnknownType(t *testing.T) {
	factory := NewDocumentFactory()

	doc := factory.Create("unknown", "test")
	if doc != nil {
		t.Error("expected nil for unknown document type")
	}
}

func TestPDFDocument(t *testing.T) {
	pdf := &PDFDocument{name: "report"}

	open := pdf.Open()
	if open == "" {
		t.Error("Open() should return non-empty string")
	}

	save := pdf.Save()
	if save == "" {
		t.Error("Save() should return non-empty string")
	}

	if pdf.GetExtension() != ".pdf" {
		t.Errorf("GetExtension() = %q; want .pdf", pdf.GetExtension())
	}
}

func TestEmailNotificationCreator(t *testing.T) {
	creator := &EmailNotificationCreator{recipient: "test@example.com"}
	notification := creator.CreateNotification()

	if notification == nil {
		t.Error("expected non-nil notification")
	}

	if notification.GetChannel() != "email" {
		t.Errorf("GetChannel() = %q; want email", notification.GetChannel())
	}

	result := notification.Send("Hello")
	if result == "" {
		t.Error("Send() should return non-empty string")
	}
}

func TestSMSNotificationCreator(t *testing.T) {
	creator := &SMSNotificationCreator{phoneNumber: "+1234567890"}
	notification := creator.CreateNotification()

	if notification.GetChannel() != "sms" {
		t.Errorf("GetChannel() = %q; want sms", notification.GetChannel())
	}
}

func TestCircleFactory(t *testing.T) {
	factory := CircleFactory(5)

	circle1 := factory()
	circle2 := factory()

	if circle1.Name() != "Circle" {
		t.Errorf("Name() = %q; want Circle", circle1.Name())
	}

	// Both should have same area
	if circle1.Area() != circle2.Area() {
		t.Error("circles from same factory should have same area")
	}
}

func TestRectangleFactory(t *testing.T) {
	factory := RectangleFactory(4, 3)

	rect := factory()

	if rect.Name() != "Rectangle" {
		t.Errorf("Name() = %q; want Rectangle", rect.Name())
	}

	expectedArea := 12.0
	if rect.Area() != expectedArea {
		t.Errorf("Area() = %f; want %f", rect.Area(), expectedArea)
	}
}

func TestCircleArea(t *testing.T) {
	circle := &Circle{radius: 2}
	expected := 3.14159 * 4

	if circle.Area() < expected-0.01 || circle.Area() > expected+0.01 {
		t.Errorf("Area() = %f; want %f", circle.Area(), expected)
	}
}

func TestRectangleArea(t *testing.T) {
	rect := &Rectangle{width: 5, height: 4}

	if rect.Area() != 20 {
		t.Errorf("Area() = %f; want 20", rect.Area())
	}
}

// Benchmark

func BenchmarkVehicleFactory(b *testing.B) {
	for i := 0; i < b.N; i++ {
		VehicleFactory("car")
	}
}

func BenchmarkDocumentFactory(b *testing.B) {
	factory := NewDocumentFactory()
	factory.Register("pdf", func(name string) Document { return &PDFDocument{name: name} })

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		factory.Create("pdf", "test")
	}
}

func BenchmarkFunctionalFactory(b *testing.B) {
	factory := CircleFactory(5)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		factory()
	}
}
