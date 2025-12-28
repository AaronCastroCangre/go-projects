package main

import (
	"sync"
	"testing"
)

func TestGetDatabaseSingleton(t *testing.T) {
	db1 := GetDatabase()
	db2 := GetDatabase()

	if db1 != db2 {
		t.Error("GetDatabase should return the same instance")
	}
}

func TestGetDatabaseConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	instances := make([]*Database, 100)

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			instances[index] = GetDatabase()
		}(i)
	}

	wg.Wait()

	// All instances should be the same
	for i := 1; i < 100; i++ {
		if instances[i] != instances[0] {
			t.Error("Concurrent GetDatabase calls should return the same instance")
		}
	}
}

func TestDatabaseQuery(t *testing.T) {
	db := GetDatabase()
	result := db.Query("SELECT * FROM users")

	if result == "" {
		t.Error("Query should return a non-empty result")
	}
}

func TestGetLoggerSingleton(t *testing.T) {
	logger1 := GetLogger()
	logger2 := GetLogger()

	if logger1 != logger2 {
		t.Error("GetLogger should return the same instance")
	}
}

func TestLoggerSetLevel(t *testing.T) {
	logger := GetLogger()
	logger.SetLevel("ERROR")

	if logger.level != "ERROR" {
		t.Errorf("level = %q; want ERROR", logger.level)
	}
}

func TestGetConfigSingleton(t *testing.T) {
	config1 := GetConfig()
	config2 := GetConfig()

	if config1 != config2 {
		t.Error("GetConfig should return the same instance")
	}
}

func TestConfigSetGet(t *testing.T) {
	config := GetConfig()

	config.Set("test_key", "test_value")

	value, ok := config.Get("test_key")
	if !ok {
		t.Error("test_key should exist")
	}

	if value != "test_value" {
		t.Errorf("value = %v; want test_value", value)
	}
}

func TestConfigGetNotFound(t *testing.T) {
	config := GetConfig()

	_, ok := config.Get("nonexistent_key")
	if ok {
		t.Error("nonexistent key should not be found")
	}
}

func TestConfigConcurrentAccess(t *testing.T) {
	config := GetConfig()
	var wg sync.WaitGroup

	// Concurrent writes
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			config.Set("key", n)
		}(i)
	}

	// Concurrent reads
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			config.Get("key")
		}()
	}

	wg.Wait()
	// No race condition should occur
}

// Benchmark

func BenchmarkGetDatabase(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GetDatabase()
	}
}

func BenchmarkGetLogger(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GetLogger()
	}
}

func BenchmarkGetConfig(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GetConfig()
	}
}
