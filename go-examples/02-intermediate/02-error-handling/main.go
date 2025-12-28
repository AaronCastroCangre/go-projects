// Package main demonstrates Go error handling
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// ===================
// Sentinel Errors
// ===================

// Define package-level sentinel errors
var (
	ErrNotFound     = errors.New("not found")
	ErrInvalidInput = errors.New("invalid input")
	ErrUnauthorized = errors.New("unauthorized")
	ErrTimeout      = errors.New("operation timed out")
)

// ===================
// Custom Error Types
// ===================

// ValidationError represents a validation failure
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// HTTPError represents an HTTP error with status code
type HTTPError struct {
	StatusCode int
	Message    string
	Cause      error
}

func (e *HTTPError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("HTTP %d: %s (caused by: %v)", e.StatusCode, e.Message, e.Cause)
	}
	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Message)
}

// Unwrap allows errors.Is and errors.As to check the cause
func (e *HTTPError) Unwrap() error {
	return e.Cause
}

// DatabaseError represents a database operation error
type DatabaseError struct {
	Operation string
	Table     string
	Err       error
}

func (e *DatabaseError) Error() string {
	return fmt.Sprintf("database error during %s on %s: %v", e.Operation, e.Table, e.Err)
}

func (e *DatabaseError) Unwrap() error {
	return e.Err
}

// ===================
// Error Wrapping (Go 1.13+)
// ===================

func readFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// Wrap error with context using %w
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}
	return data, nil
}

func parseConfig(path string) (map[string]string, error) {
	data, err := readFile(path)
	if err != nil {
		return nil, fmt.Errorf("parseConfig: %w", err)
	}

	// Simulate parsing
	_ = data
	return map[string]string{"key": "value"}, nil
}

// ===================
// Functions That Return Errors
// ===================

// Divide performs division with error handling
func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// ParsePositiveInt parses a positive integer
func ParsePositiveInt(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("cannot parse %q as integer: %w", s, err)
	}
	if n <= 0 {
		return 0, &ValidationError{Field: "number", Message: "must be positive"}
	}
	return n, nil
}

// FetchUser simulates fetching a user
func FetchUser(id int) (*User, error) {
	if id <= 0 {
		return nil, &ValidationError{Field: "id", Message: "must be positive"}
	}

	// Simulate user not found
	if id == 999 {
		return nil, ErrNotFound
	}

	// Simulate database error
	if id == 666 {
		return nil, &DatabaseError{
			Operation: "SELECT",
			Table:     "users",
			Err:       errors.New("connection refused"),
		}
	}

	return &User{ID: id, Name: fmt.Sprintf("User%d", id)}, nil
}

// User represents a user
type User struct {
	ID   int
	Name string
}

// ===================
// Panic and Recover
// ===================

// SafeExecute recovers from panics
func SafeExecute(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic recovered: %v", r)
		}
	}()

	fn()
	return nil
}

// MustParse panics if parsing fails (use sparingly!)
func MustParse(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(fmt.Sprintf("MustParse(%q): %v", s, err))
	}
	return n
}

func main() {
	// ===================
	// Basic Error Handling
	// ===================
	fmt.Println("=== Basic Error Handling ===")

	result, err := Divide(10, 2)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}

	result, err = Divide(10, 0)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}

	// ===================
	// Sentinel Errors
	// ===================
	fmt.Println("\n=== Sentinel Errors ===")

	_, err = FetchUser(999)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			fmt.Println("User not found (using errors.Is)")
		} else {
			fmt.Printf("Other error: %v\n", err)
		}
	}

	// ===================
	// Custom Error Types
	// ===================
	fmt.Println("\n=== Custom Error Types ===")

	_, err = ParsePositiveInt("-5")
	if err != nil {
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			fmt.Printf("Validation error: field=%s, message=%s\n",
				validationErr.Field, validationErr.Message)
		} else {
			fmt.Printf("Other error: %v\n", err)
		}
	}

	// ===================
	// Database Error with Unwrap
	// ===================
	fmt.Println("\n=== Database Error (Unwrap) ===")

	_, err = FetchUser(666)
	if err != nil {
		var dbErr *DatabaseError
		if errors.As(err, &dbErr) {
			fmt.Printf("Database error: %s on %s\n", dbErr.Operation, dbErr.Table)
			fmt.Printf("Underlying error: %v\n", dbErr.Unwrap())
		}
	}

	// ===================
	// Error Wrapping
	// ===================
	fmt.Println("\n=== Error Wrapping ===")

	_, err = parseConfig("/nonexistent/config.yaml")
	if err != nil {
		fmt.Printf("Error: %v\n", err)

		// Check for wrapped os.PathError
		var pathErr *os.PathError
		if errors.As(err, &pathErr) {
			fmt.Printf("Path error: Op=%s, Path=%s\n", pathErr.Op, pathErr.Path)
		}
	}

	// ===================
	// HTTP Error Example
	// ===================
	fmt.Println("\n=== HTTP Error Example ===")

	httpErr := &HTTPError{
		StatusCode: 500,
		Message:    "Internal Server Error",
		Cause:      ErrTimeout,
	}

	fmt.Printf("HTTP Error: %v\n", httpErr)

	// Check if cause is timeout
	if errors.Is(httpErr, ErrTimeout) {
		fmt.Println("This error was caused by a timeout")
	}

	// ===================
	// Error Handling Patterns
	// ===================
	fmt.Println("\n=== Error Handling Patterns ===")

	// Pattern 1: Early return
	user, err := FetchUser(1)
	if err != nil {
		fmt.Printf("Failed to fetch user: %v\n", err)
	} else {
		fmt.Printf("Fetched user: %+v\n", user)
	}

	// Pattern 2: Define errors at the top
	fmt.Println("Sentinel errors are defined at package level")

	// Pattern 3: Wrap errors with context
	_, err = readFile("/path/to/file")
	if err != nil {
		fmt.Printf("Wrapped error: %v\n", err)
	}

	// ===================
	// Panic and Recover
	// ===================
	fmt.Println("\n=== Panic and Recover ===")

	// Safe execution
	err = SafeExecute(func() {
		panic("something went wrong!")
	})
	if err != nil {
		fmt.Printf("Recovered: %v\n", err)
	}

	// Normal execution
	err = SafeExecute(func() {
		fmt.Println("Normal execution")
	})
	if err == nil {
		fmt.Println("No panic occurred")
	}

	// ===================
	// Multiple Error Handling
	// ===================
	fmt.Println("\n=== Multiple Error Handling ===")

	errs := ValidateUser("", -5, "invalid-email")
	if len(errs) > 0 {
		fmt.Println("Validation errors:")
		for _, e := range errs {
			fmt.Printf("  - %v\n", e)
		}
	}

	// ===================
	// Defer with Error Handling
	// ===================
	fmt.Println("\n=== Defer with Error Handling ===")

	err = ProcessFile("/tmp/test.txt")
	if err != nil {
		fmt.Printf("ProcessFile error: %v\n", err)
	}

	// ===================
	// Best Practices
	// ===================
	fmt.Println("\n=== Error Handling Best Practices ===")
	fmt.Println("1. Always check errors")
	fmt.Println("2. Add context when wrapping")
	fmt.Println("3. Use sentinel errors for expected conditions")
	fmt.Println("4. Use custom types for rich error info")
	fmt.Println("5. Don't ignore errors (use _ sparingly)")
	fmt.Println("6. Prefer errors over panics")
}

// ValidateUser validates user data and returns all errors
func ValidateUser(name string, age int, email string) []error {
	var errs []error

	if name == "" {
		errs = append(errs, &ValidationError{Field: "name", Message: "required"})
	}

	if age < 0 {
		errs = append(errs, &ValidationError{Field: "age", Message: "must be non-negative"})
	}

	if !isValidEmail(email) {
		errs = append(errs, &ValidationError{Field: "email", Message: "invalid format"})
	}

	return errs
}

// isValidEmail is a simple email validation
func isValidEmail(email string) bool {
	for i, c := range email {
		if c == '@' && i > 0 && i < len(email)-1 {
			return true
		}
	}
	return false
}

// ProcessFile demonstrates defer with error handling
func ProcessFile(path string) (err error) {
	// In real code, we'd open a file here
	fmt.Printf("Processing file: %s\n", path)

	// Simulated cleanup with defer
	defer func() {
		// Cleanup logic
		fmt.Println("Cleaning up...")
		// If cleanup fails, we could update err
	}()

	// Simulated processing
	return nil
}

// Result represents either a value or an error
type Result struct {
	Value interface{}
	Err   error
}

// NewResult creates a new Result
func NewResult(value interface{}, err error) Result {
	return Result{Value: value, Err: err}
}

// IsOk returns true if there's no error
func (r Result) IsOk() bool {
	return r.Err == nil
}

// Unwrap returns the value or panics if there's an error
func (r Result) Unwrap() interface{} {
	if r.Err != nil {
		panic(r.Err)
	}
	return r.Value
}
