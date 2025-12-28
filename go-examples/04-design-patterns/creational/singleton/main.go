// Package main demonstrates the Singleton pattern
// Singleton ensures a class has only one instance with global access
package main

import (
	"fmt"
	"sync"
)

// ===================
// Thread-Safe Singleton using sync.Once
// ===================

// Database represents a database connection (singleton)
type Database struct {
	connection string
}

var (
	dbInstance *Database
	dbOnce     sync.Once
)

// GetDatabase returns the singleton database instance
func GetDatabase() *Database {
	dbOnce.Do(func() {
		fmt.Println("Creating database connection...")
		dbInstance = &Database{
			connection: "mongodb://localhost:27017",
		}
	})
	return dbInstance
}

// Query executes a database query
func (d *Database) Query(sql string) string {
	return fmt.Sprintf("Executing on %s: %s", d.connection, sql)
}

// ===================
// Singleton with Lazy Initialization
// ===================

// Logger is a singleton logger
type Logger struct {
	level string
}

var (
	loggerInstance *Logger
	loggerOnce     sync.Once
)

// GetLogger returns the singleton logger
func GetLogger() *Logger {
	loggerOnce.Do(func() {
		loggerInstance = &Logger{level: "INFO"}
	})
	return loggerInstance
}

// Log logs a message
func (l *Logger) Log(message string) {
	fmt.Printf("[%s] %s\n", l.level, message)
}

// SetLevel sets the log level
func (l *Logger) SetLevel(level string) {
	l.level = level
}

// ===================
// Configuration Singleton
// ===================

// Config holds application configuration
type Config struct {
	Host     string
	Port     int
	Debug    bool
	settings map[string]interface{}
	mu       sync.RWMutex
}

var (
	configInstance *Config
	configOnce     sync.Once
)

// GetConfig returns the singleton config
func GetConfig() *Config {
	configOnce.Do(func() {
		configInstance = &Config{
			Host:     "localhost",
			Port:     8080,
			Debug:    false,
			settings: make(map[string]interface{}),
		}
	})
	return configInstance
}

// Set sets a configuration value (thread-safe)
func (c *Config) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.settings[key] = value
}

// Get gets a configuration value (thread-safe)
func (c *Config) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.settings[key]
	return val, ok
}

func main() {
	fmt.Println("=== Singleton Pattern ===")
	fmt.Println("Ensures only one instance exists")
	fmt.Println()

	// ===================
	// Database Singleton
	// ===================
	fmt.Println("=== Database Singleton ===")

	// Get instance multiple times - only creates once
	db1 := GetDatabase()
	db2 := GetDatabase()
	db3 := GetDatabase()

	fmt.Printf("db1 == db2: %t\n", db1 == db2)
	fmt.Printf("db2 == db3: %t\n", db2 == db3)

	result := db1.Query("SELECT * FROM users")
	fmt.Println(result)

	// ===================
	// Logger Singleton
	// ===================
	fmt.Println("\n=== Logger Singleton ===")

	logger1 := GetLogger()
	logger2 := GetLogger()

	fmt.Printf("logger1 == logger2: %t\n", logger1 == logger2)

	logger1.Log("Application started")
	logger1.SetLevel("DEBUG")
	logger2.Log("This is debug message") // Uses same instance, so level is DEBUG

	// ===================
	// Config Singleton
	// ===================
	fmt.Println("\n=== Config Singleton ===")

	config := GetConfig()
	fmt.Printf("Host: %s, Port: %d\n", config.Host, config.Port)

	config.Set("database_url", "postgres://localhost:5432")
	config.Set("cache_enabled", true)

	if url, ok := config.Get("database_url"); ok {
		fmt.Printf("database_url: %s\n", url)
	}

	// ===================
	// Concurrent Access
	// ===================
	fmt.Println("\n=== Concurrent Access ===")

	var wg sync.WaitGroup
	instances := make([]*Database, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			instances[index] = GetDatabase()
		}(i)
	}

	wg.Wait()

	// Verify all instances are the same
	allSame := true
	for i := 1; i < 10; i++ {
		if instances[i] != instances[0] {
			allSame = false
			break
		}
	}
	fmt.Printf("All 10 concurrent calls returned same instance: %t\n", allSame)
}
