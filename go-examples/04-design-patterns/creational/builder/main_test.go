package main

import (
	"strings"
	"testing"
)

func TestHouseBuilder(t *testing.T) {
	house := NewHouseBuilder().
		SetFoundation("concrete").
		SetWalls("brick").
		SetRoof("tile").
		SetWindows(4).
		SetDoors(2).
		Build()

	if house.Foundation != "concrete" {
		t.Errorf("Foundation = %q; want concrete", house.Foundation)
	}

	if house.Walls != "brick" {
		t.Errorf("Walls = %q; want brick", house.Walls)
	}

	if house.Windows != 4 {
		t.Errorf("Windows = %d; want 4", house.Windows)
	}
}

func TestHouseBuilderWithExtras(t *testing.T) {
	house := NewHouseBuilder().
		SetFoundation("concrete").
		SetGarage(true).
		SetSwimmingPool(true).
		SetGarden(true).
		Build()

	if !house.Garage {
		t.Error("expected garage")
	}

	if !house.SwimmingPool {
		t.Error("expected swimming pool")
	}

	if !house.Garden {
		t.Error("expected garden")
	}
}

func TestHouseString(t *testing.T) {
	house := &House{
		Foundation: "concrete",
		Walls:      "brick",
		Roof:       "tile",
		Windows:    4,
		Doors:      2,
		Garage:     true,
	}

	str := house.String()

	if !strings.Contains(str, "concrete") {
		t.Error("String should contain foundation")
	}

	if !strings.Contains(str, "Garage") {
		t.Error("String should contain Garage")
	}
}

func TestHouseDirectorSimple(t *testing.T) {
	director := NewHouseDirector(NewHouseBuilder())
	house := director.BuildSimpleHouse()

	if house == nil {
		t.Fatal("expected non-nil house")
	}

	if house.Foundation == "" {
		t.Error("simple house should have foundation")
	}

	if house.Garage {
		t.Error("simple house should not have garage")
	}
}

func TestHouseDirectorLuxury(t *testing.T) {
	director := NewHouseDirector(NewHouseBuilder())
	house := director.BuildLuxuryHouse()

	if !house.Garage {
		t.Error("luxury house should have garage")
	}

	if !house.SwimmingPool {
		t.Error("luxury house should have pool")
	}

	if !house.Garden {
		t.Error("luxury house should have garden")
	}
}

func TestNewServerDefaults(t *testing.T) {
	server := NewServer()

	if server.Host != "localhost" {
		t.Errorf("Host = %q; want localhost", server.Host)
	}

	if server.Port != 8080 {
		t.Errorf("Port = %d; want 8080", server.Port)
	}

	if server.TLS {
		t.Error("TLS should be false by default")
	}
}

func TestNewServerWithOptions(t *testing.T) {
	server := NewServer(
		WithHost("0.0.0.0"),
		WithPort(443),
		WithTLS(true),
		WithMaxConns(500),
	)

	if server.Host != "0.0.0.0" {
		t.Errorf("Host = %q; want 0.0.0.0", server.Host)
	}

	if server.Port != 443 {
		t.Errorf("Port = %d; want 443", server.Port)
	}

	if !server.TLS {
		t.Error("TLS should be true")
	}

	if server.MaxConns != 500 {
		t.Errorf("MaxConns = %d; want 500", server.MaxConns)
	}
}

func TestServerWithBuffers(t *testing.T) {
	server := NewServer(
		WithBuffers(8192, 8192),
	)

	if server.ReadBuffer != 8192 {
		t.Errorf("ReadBuffer = %d; want 8192", server.ReadBuffer)
	}

	if server.WriteBuffer != 8192 {
		t.Errorf("WriteBuffer = %d; want 8192", server.WriteBuffer)
	}
}

func TestQueryBuilder(t *testing.T) {
	query := NewQueryBuilder().
		Select("id", "name").
		From("users").
		Where("active = true").
		OrderBy("name").
		Limit(10).
		Build()

	if !strings.Contains(query, "SELECT id, name") {
		t.Error("query should contain SELECT columns")
	}

	if !strings.Contains(query, "FROM users") {
		t.Error("query should contain FROM table")
	}

	if !strings.Contains(query, "WHERE active = true") {
		t.Error("query should contain WHERE clause")
	}

	if !strings.Contains(query, "ORDER BY name") {
		t.Error("query should contain ORDER BY")
	}

	if !strings.Contains(query, "LIMIT 10") {
		t.Error("query should contain LIMIT")
	}
}

func TestQueryBuilderMultipleWhere(t *testing.T) {
	query := NewQueryBuilder().
		From("products").
		Where("price > 100").
		Where("stock > 0").
		Build()

	if !strings.Contains(query, "price > 100 AND stock > 0") {
		t.Error("multiple WHERE conditions should be joined with AND")
	}
}

func TestQueryBuilderWithOffset(t *testing.T) {
	query := NewQueryBuilder().
		From("items").
		Limit(10).
		Offset(20).
		Build()

	if !strings.Contains(query, "LIMIT 10") {
		t.Error("query should contain LIMIT")
	}

	if !strings.Contains(query, "OFFSET 20") {
		t.Error("query should contain OFFSET")
	}
}

func TestQueryBuilderMinimal(t *testing.T) {
	query := NewQueryBuilder().
		From("users").
		Build()

	expected := "SELECT * FROM users"
	if query != expected {
		t.Errorf("query = %q; want %q", query, expected)
	}
}

// Benchmark

func BenchmarkHouseBuilder(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewHouseBuilder().
			SetFoundation("concrete").
			SetWalls("brick").
			SetRoof("tile").
			SetWindows(4).
			SetDoors(2).
			Build()
	}
}

func BenchmarkNewServer(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewServer(
			WithHost("0.0.0.0"),
			WithPort(443),
			WithTLS(true),
		)
	}
}

func BenchmarkQueryBuilder(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewQueryBuilder().
			Select("id", "name", "email").
			From("users").
			Where("active = true").
			OrderBy("name").
			Limit(10).
			Build()
	}
}
