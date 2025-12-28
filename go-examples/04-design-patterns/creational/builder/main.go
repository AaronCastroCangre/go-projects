// Package main demonstrates the Builder pattern
// Builder constructs complex objects step by step
package main

import (
	"fmt"
	"strings"
)

// ===================
// Classic Builder Pattern
// ===================

// House is the product
type House struct {
	Foundation  string
	Walls       string
	Roof        string
	Windows     int
	Doors       int
	Garage      bool
	SwimmingPool bool
	Garden      bool
}

// String returns a string representation
func (h *House) String() string {
	features := []string{
		fmt.Sprintf("Foundation: %s", h.Foundation),
		fmt.Sprintf("Walls: %s", h.Walls),
		fmt.Sprintf("Roof: %s", h.Roof),
		fmt.Sprintf("Windows: %d", h.Windows),
		fmt.Sprintf("Doors: %d", h.Doors),
	}
	if h.Garage {
		features = append(features, "Has Garage")
	}
	if h.SwimmingPool {
		features = append(features, "Has Swimming Pool")
	}
	if h.Garden {
		features = append(features, "Has Garden")
	}
	return strings.Join(features, ", ")
}

// HouseBuilder is the builder interface
type HouseBuilder interface {
	SetFoundation(foundation string) HouseBuilder
	SetWalls(walls string) HouseBuilder
	SetRoof(roof string) HouseBuilder
	SetWindows(count int) HouseBuilder
	SetDoors(count int) HouseBuilder
	SetGarage(hasGarage bool) HouseBuilder
	SetSwimmingPool(hasPool bool) HouseBuilder
	SetGarden(hasGarden bool) HouseBuilder
	Build() *House
}

// ConcreteHouseBuilder implements HouseBuilder
type ConcreteHouseBuilder struct {
	house *House
}

// NewHouseBuilder creates a new builder
func NewHouseBuilder() *ConcreteHouseBuilder {
	return &ConcreteHouseBuilder{house: &House{}}
}

func (b *ConcreteHouseBuilder) SetFoundation(foundation string) HouseBuilder {
	b.house.Foundation = foundation
	return b
}

func (b *ConcreteHouseBuilder) SetWalls(walls string) HouseBuilder {
	b.house.Walls = walls
	return b
}

func (b *ConcreteHouseBuilder) SetRoof(roof string) HouseBuilder {
	b.house.Roof = roof
	return b
}

func (b *ConcreteHouseBuilder) SetWindows(count int) HouseBuilder {
	b.house.Windows = count
	return b
}

func (b *ConcreteHouseBuilder) SetDoors(count int) HouseBuilder {
	b.house.Doors = count
	return b
}

func (b *ConcreteHouseBuilder) SetGarage(hasGarage bool) HouseBuilder {
	b.house.Garage = hasGarage
	return b
}

func (b *ConcreteHouseBuilder) SetSwimmingPool(hasPool bool) HouseBuilder {
	b.house.SwimmingPool = hasPool
	return b
}

func (b *ConcreteHouseBuilder) SetGarden(hasGarden bool) HouseBuilder {
	b.house.Garden = hasGarden
	return b
}

func (b *ConcreteHouseBuilder) Build() *House {
	return b.house
}

// ===================
// Director (Optional)
// ===================

// HouseDirector orchestrates building
type HouseDirector struct {
	builder HouseBuilder
}

// NewHouseDirector creates a director
func NewHouseDirector(builder HouseBuilder) *HouseDirector {
	return &HouseDirector{builder: builder}
}

// BuildSimpleHouse builds a simple house
func (d *HouseDirector) BuildSimpleHouse() *House {
	return d.builder.
		SetFoundation("concrete").
		SetWalls("brick").
		SetRoof("shingle").
		SetWindows(4).
		SetDoors(2).
		Build()
}

// BuildLuxuryHouse builds a luxury house
func (d *HouseDirector) BuildLuxuryHouse() *House {
	return d.builder.
		SetFoundation("reinforced concrete").
		SetWalls("stone").
		SetRoof("tile").
		SetWindows(12).
		SetDoors(5).
		SetGarage(true).
		SetSwimmingPool(true).
		SetGarden(true).
		Build()
}

// ===================
// Functional Options Builder
// ===================

// Server configuration
type Server struct {
	Host         string
	Port         int
	Timeout      int
	MaxConns     int
	TLS          bool
	ReadBuffer   int
	WriteBuffer  int
}

// ServerOption is a functional option
type ServerOption func(*Server)

// WithHost sets the host
func WithHost(host string) ServerOption {
	return func(s *Server) {
		s.Host = host
	}
}

// WithPort sets the port
func WithPort(port int) ServerOption {
	return func(s *Server) {
		s.Port = port
	}
}

// WithTimeout sets the timeout
func WithTimeout(timeout int) ServerOption {
	return func(s *Server) {
		s.Timeout = timeout
	}
}

// WithMaxConns sets max connections
func WithMaxConns(maxConns int) ServerOption {
	return func(s *Server) {
		s.MaxConns = maxConns
	}
}

// WithTLS enables TLS
func WithTLS(enabled bool) ServerOption {
	return func(s *Server) {
		s.TLS = enabled
	}
}

// WithBuffers sets buffer sizes
func WithBuffers(read, write int) ServerOption {
	return func(s *Server) {
		s.ReadBuffer = read
		s.WriteBuffer = write
	}
}

// NewServer creates a server with options
func NewServer(opts ...ServerOption) *Server {
	// Default values
	server := &Server{
		Host:        "localhost",
		Port:        8080,
		Timeout:     30,
		MaxConns:    100,
		TLS:         false,
		ReadBuffer:  4096,
		WriteBuffer: 4096,
	}

	// Apply options
	for _, opt := range opts {
		opt(server)
	}

	return server
}

// ===================
// Query Builder
// ===================

// QueryBuilder builds SQL queries
type QueryBuilder struct {
	table      string
	columns    []string
	conditions []string
	orderBy    string
	limit      int
	offset     int
}

// NewQueryBuilder creates a query builder
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{
		columns: []string{"*"},
	}
}

// Select sets columns
func (q *QueryBuilder) Select(columns ...string) *QueryBuilder {
	q.columns = columns
	return q
}

// From sets the table
func (q *QueryBuilder) From(table string) *QueryBuilder {
	q.table = table
	return q
}

// Where adds a condition
func (q *QueryBuilder) Where(condition string) *QueryBuilder {
	q.conditions = append(q.conditions, condition)
	return q
}

// OrderBy sets ordering
func (q *QueryBuilder) OrderBy(column string) *QueryBuilder {
	q.orderBy = column
	return q
}

// Limit sets limit
func (q *QueryBuilder) Limit(limit int) *QueryBuilder {
	q.limit = limit
	return q
}

// Offset sets offset
func (q *QueryBuilder) Offset(offset int) *QueryBuilder {
	q.offset = offset
	return q
}

// Build generates the SQL query
func (q *QueryBuilder) Build() string {
	query := fmt.Sprintf("SELECT %s FROM %s",
		strings.Join(q.columns, ", "),
		q.table)

	if len(q.conditions) > 0 {
		query += " WHERE " + strings.Join(q.conditions, " AND ")
	}

	if q.orderBy != "" {
		query += " ORDER BY " + q.orderBy
	}

	if q.limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", q.limit)
	}

	if q.offset > 0 {
		query += fmt.Sprintf(" OFFSET %d", q.offset)
	}

	return query
}

func main() {
	fmt.Println("=== Builder Pattern ===")
	fmt.Println("Constructs complex objects step by step")
	fmt.Println()

	// ===================
	// Classic Builder with Fluent API
	// ===================
	fmt.Println("=== Classic Builder ===")

	house := NewHouseBuilder().
		SetFoundation("concrete").
		SetWalls("brick").
		SetRoof("metal").
		SetWindows(6).
		SetDoors(3).
		SetGarage(true).
		Build()

	fmt.Println("Custom house:", house)

	// ===================
	// Using Director
	// ===================
	fmt.Println("\n=== Using Director ===")

	director := NewHouseDirector(NewHouseBuilder())

	simpleHouse := director.BuildSimpleHouse()
	fmt.Println("Simple house:", simpleHouse)

	director = NewHouseDirector(NewHouseBuilder())
	luxuryHouse := director.BuildLuxuryHouse()
	fmt.Println("Luxury house:", luxuryHouse)

	// ===================
	// Functional Options
	// ===================
	fmt.Println("\n=== Functional Options ===")

	// Default server
	server1 := NewServer()
	fmt.Printf("Default: %+v\n", server1)

	// Custom server
	server2 := NewServer(
		WithHost("0.0.0.0"),
		WithPort(443),
		WithTLS(true),
		WithMaxConns(1000),
		WithTimeout(60),
	)
	fmt.Printf("Custom: %+v\n", server2)

	// ===================
	// Query Builder
	// ===================
	fmt.Println("\n=== Query Builder ===")

	query1 := NewQueryBuilder().
		Select("id", "name", "email").
		From("users").
		Where("active = true").
		Where("age >= 18").
		OrderBy("name").
		Limit(10).
		Build()

	fmt.Println("Query 1:", query1)

	query2 := NewQueryBuilder().
		From("products").
		Where("price > 100").
		Limit(5).
		Offset(10).
		Build()

	fmt.Println("Query 2:", query2)
}
