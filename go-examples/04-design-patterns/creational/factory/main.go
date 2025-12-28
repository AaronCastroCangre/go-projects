// Package main demonstrates the Factory pattern
// Factory creates objects without exposing instantiation logic
package main

import "fmt"

// ===================
// Simple Factory
// ===================

// Vehicle is the product interface
type Vehicle interface {
	Drive() string
	GetType() string
}

// Car is a concrete product
type Car struct{}

func (c *Car) Drive() string    { return "Driving a car on the road" }
func (c *Car) GetType() string  { return "Car" }

// Motorcycle is a concrete product
type Motorcycle struct{}

func (m *Motorcycle) Drive() string   { return "Riding a motorcycle" }
func (m *Motorcycle) GetType() string { return "Motorcycle" }

// Truck is a concrete product
type Truck struct{}

func (t *Truck) Drive() string   { return "Hauling cargo in a truck" }
func (t *Truck) GetType() string { return "Truck" }

// VehicleFactory creates vehicles
func VehicleFactory(vehicleType string) Vehicle {
	switch vehicleType {
	case "car":
		return &Car{}
	case "motorcycle":
		return &Motorcycle{}
	case "truck":
		return &Truck{}
	default:
		return nil
	}
}

// ===================
// Factory with Registration
// ===================

// Document is the product interface
type Document interface {
	Open() string
	Save() string
	GetExtension() string
}

// PDFDocument is a concrete product
type PDFDocument struct{ name string }

func (p *PDFDocument) Open() string         { return fmt.Sprintf("Opening PDF: %s", p.name) }
func (p *PDFDocument) Save() string         { return fmt.Sprintf("Saving PDF: %s", p.name) }
func (p *PDFDocument) GetExtension() string { return ".pdf" }

// WordDocument is a concrete product
type WordDocument struct{ name string }

func (w *WordDocument) Open() string         { return fmt.Sprintf("Opening Word: %s", w.name) }
func (w *WordDocument) Save() string         { return fmt.Sprintf("Saving Word: %s", w.name) }
func (w *WordDocument) GetExtension() string { return ".docx" }

// ExcelDocument is a concrete product
type ExcelDocument struct{ name string }

func (e *ExcelDocument) Open() string         { return fmt.Sprintf("Opening Excel: %s", e.name) }
func (e *ExcelDocument) Save() string         { return fmt.Sprintf("Saving Excel: %s", e.name) }
func (e *ExcelDocument) GetExtension() string { return ".xlsx" }

// DocumentFactory with registration
type DocumentFactory struct {
	creators map[string]func(string) Document
}

// NewDocumentFactory creates a new factory
func NewDocumentFactory() *DocumentFactory {
	return &DocumentFactory{
		creators: make(map[string]func(string) Document),
	}
}

// Register registers a document creator
func (f *DocumentFactory) Register(docType string, creator func(string) Document) {
	f.creators[docType] = creator
}

// Create creates a document
func (f *DocumentFactory) Create(docType, name string) Document {
	if creator, ok := f.creators[docType]; ok {
		return creator(name)
	}
	return nil
}

// ===================
// Factory Method Pattern
// ===================

// Notification is the product interface
type Notification interface {
	Send(message string) string
	GetChannel() string
}

// EmailNotification is a concrete product
type EmailNotification struct {
	recipient string
}

func (e *EmailNotification) Send(message string) string {
	return fmt.Sprintf("Email to %s: %s", e.recipient, message)
}
func (e *EmailNotification) GetChannel() string { return "email" }

// SMSNotification is a concrete product
type SMSNotification struct {
	phoneNumber string
}

func (s *SMSNotification) Send(message string) string {
	return fmt.Sprintf("SMS to %s: %s", s.phoneNumber, message)
}
func (s *SMSNotification) GetChannel() string { return "sms" }

// PushNotification is a concrete product
type PushNotification struct {
	deviceToken string
}

func (p *PushNotification) Send(message string) string {
	return fmt.Sprintf("Push to %s: %s", p.deviceToken, message)
}
func (p *PushNotification) GetChannel() string { return "push" }

// NotificationCreator is the factory interface
type NotificationCreator interface {
	CreateNotification() Notification
}

// EmailNotificationCreator creates email notifications
type EmailNotificationCreator struct {
	recipient string
}

func (c *EmailNotificationCreator) CreateNotification() Notification {
	return &EmailNotification{recipient: c.recipient}
}

// SMSNotificationCreator creates SMS notifications
type SMSNotificationCreator struct {
	phoneNumber string
}

func (c *SMSNotificationCreator) CreateNotification() Notification {
	return &SMSNotification{phoneNumber: c.phoneNumber}
}

// ===================
// Functional Factory
// ===================

// Shape is a simple interface
type Shape interface {
	Area() float64
	Name() string
}

// Circle shape
type Circle struct{ radius float64 }

func (c *Circle) Area() float64 { return 3.14159 * c.radius * c.radius }
func (c *Circle) Name() string  { return "Circle" }

// Rectangle shape
type Rectangle struct{ width, height float64 }

func (r *Rectangle) Area() float64 { return r.width * r.height }
func (r *Rectangle) Name() string  { return "Rectangle" }

// ShapeFactory is a functional factory type
type ShapeFactory func() Shape

// CircleFactory returns a factory for circles
func CircleFactory(radius float64) ShapeFactory {
	return func() Shape {
		return &Circle{radius: radius}
	}
}

// RectangleFactory returns a factory for rectangles
func RectangleFactory(width, height float64) ShapeFactory {
	return func() Shape {
		return &Rectangle{width: width, height: height}
	}
}

func main() {
	fmt.Println("=== Factory Pattern ===")
	fmt.Println("Creates objects without exposing instantiation logic")
	fmt.Println()

	// ===================
	// Simple Factory
	// ===================
	fmt.Println("=== Simple Factory ===")

	car := VehicleFactory("car")
	motorcycle := VehicleFactory("motorcycle")
	truck := VehicleFactory("truck")

	fmt.Println(car.Drive())
	fmt.Println(motorcycle.Drive())
	fmt.Println(truck.Drive())

	// ===================
	// Factory with Registration
	// ===================
	fmt.Println("\n=== Factory with Registration ===")

	docFactory := NewDocumentFactory()

	// Register document types
	docFactory.Register("pdf", func(name string) Document { return &PDFDocument{name: name} })
	docFactory.Register("word", func(name string) Document { return &WordDocument{name: name} })
	docFactory.Register("excel", func(name string) Document { return &ExcelDocument{name: name} })

	// Create documents
	pdf := docFactory.Create("pdf", "report")
	word := docFactory.Create("word", "letter")
	excel := docFactory.Create("excel", "budget")

	fmt.Println(pdf.Open())
	fmt.Println(word.Open())
	fmt.Println(excel.Open())

	// ===================
	// Factory Method
	// ===================
	fmt.Println("\n=== Factory Method ===")

	emailCreator := &EmailNotificationCreator{recipient: "user@example.com"}
	smsCreator := &SMSNotificationCreator{phoneNumber: "+1234567890"}

	emailNotif := emailCreator.CreateNotification()
	smsNotif := smsCreator.CreateNotification()

	fmt.Println(emailNotif.Send("Hello!"))
	fmt.Println(smsNotif.Send("Hello!"))

	// ===================
	// Functional Factory
	// ===================
	fmt.Println("\n=== Functional Factory ===")

	circleFactory := CircleFactory(5)
	rectFactory := RectangleFactory(4, 3)

	circle := circleFactory()
	rect := rectFactory()

	fmt.Printf("%s area: %.2f\n", circle.Name(), circle.Area())
	fmt.Printf("%s area: %.2f\n", rect.Name(), rect.Area())

	// Create multiple instances
	circles := make([]Shape, 3)
	for i := range circles {
		circles[i] = circleFactory()
	}
	fmt.Printf("Created %d circles\n", len(circles))
}
