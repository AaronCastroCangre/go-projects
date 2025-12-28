// Package main demonstrates Go testing patterns
package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func main() {
	fmt.Println("=== Go Testing Examples ===")
	fmt.Println("Run 'go test -v ./...' to execute tests")
	fmt.Println()
	fmt.Println("Testing topics covered:")
	fmt.Println("1. Basic unit tests")
	fmt.Println("2. Table-driven tests")
	fmt.Println("3. Subtests")
	fmt.Println("4. Test helpers")
	fmt.Println("5. Benchmarks")
	fmt.Println("6. Examples")
	fmt.Println("7. Fuzzing")
	fmt.Println("8. Mocking interfaces")
	fmt.Println("9. HTTP testing")
	fmt.Println("10. Parallel tests")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  go test -v              # Verbose output")
	fmt.Println("  go test -cover          # Coverage report")
	fmt.Println("  go test -race           # Race detection")
	fmt.Println("  go test -bench=.        # Run benchmarks")
	fmt.Println("  go test -fuzz=FuzzXxx   # Run fuzzing")
	fmt.Println("  go test -run=TestName   # Run specific test")
}

// ===================
// Functions to Test
// ===================

// Add adds two integers
func Add(a, b int) int {
	return a + b
}

// Subtract subtracts b from a
func Subtract(a, b int) int {
	return a - b
}

// Multiply multiplies two integers
func Multiply(a, b int) int {
	return a * b
}

// Divide divides a by b, returns error on division by zero
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Max returns the larger of two integers
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Abs returns absolute value
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Reverse reverses a string
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// IsPalindrome checks if a string is a palindrome
func IsPalindrome(s string) bool {
	s = strings.ToLower(s)
	return s == Reverse(s)
}

// Contains checks if slice contains value
func Contains(slice []int, value int) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

// Sum returns sum of all elements
func Sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Factorial calculates n!
func Factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * Factorial(n-1)
}

// Fibonacci returns nth Fibonacci number
func Fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}

// ===================
// Interfaces for Mocking
// ===================

// UserRepository defines user data access
type UserRepository interface {
	FindByID(id int) (*User, error)
	Save(user *User) error
	Delete(id int) error
}

// User represents a user entity
type User struct {
	ID    int
	Name  string
	Email string
}

// UserService provides user business logic
type UserService struct {
	repo UserRepository
}

// NewUserService creates a new user service
func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(id int) (*User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user ID")
	}
	return s.repo.FindByID(id)
}

// CreateUser creates a new user
func (s *UserService) CreateUser(name, email string) (*User, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if email == "" {
		return nil, errors.New("email is required")
	}

	user := &User{
		Name:  name,
		Email: email,
	}

	err := s.repo.Save(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// ===================
// HTTP Client Wrapper
// ===================

// HTTPClient defines HTTP operations
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// APIClient wraps HTTP client
type APIClient struct {
	client  HTTPClient
	baseURL string
}

// NewAPIClient creates a new API client
func NewAPIClient(client HTTPClient, baseURL string) *APIClient {
	return &APIClient{
		client:  client,
		baseURL: baseURL,
	}
}

// Get performs a GET request
func (c *APIClient) Get(path string) (string, error) {
	req, err := http.NewRequest("GET", c.baseURL+path, nil)
	if err != nil {
		return "", err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

// ===================
// Time-dependent Code
// ===================

// Clock provides current time
type Clock interface {
	Now() time.Time
}

// RealClock returns actual system time
type RealClock struct{}

// Now returns current time
func (RealClock) Now() time.Time {
	return time.Now()
}

// Greeting returns a time-appropriate greeting
type Greeting struct {
	clock Clock
}

// NewGreeting creates a new Greeting
func NewGreeting(clock Clock) *Greeting {
	return &Greeting{clock: clock}
}

// Get returns greeting based on time of day
func (g *Greeting) Get() string {
	hour := g.clock.Now().Hour()

	switch {
	case hour < 12:
		return "Good morning"
	case hour < 17:
		return "Good afternoon"
	default:
		return "Good evening"
	}
}

// ===================
// Complex Logic
// ===================

// ValidateEmail validates an email address
func ValidateEmail(email string) error {
	if email == "" {
		return errors.New("email is required")
	}

	if !strings.Contains(email, "@") {
		return errors.New("email must contain @")
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return errors.New("email must have exactly one @")
	}

	if parts[0] == "" {
		return errors.New("email must have local part")
	}

	if !strings.Contains(parts[1], ".") {
		return errors.New("email domain must contain .")
	}

	return nil
}

// ValidatePassword validates a password
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}

	hasUpper := false
	hasLower := false
	hasDigit := false

	for _, c := range password {
		switch {
		case c >= 'A' && c <= 'Z':
			hasUpper = true
		case c >= 'a' && c <= 'z':
			hasLower = true
		case c >= '0' && c <= '9':
			hasDigit = true
		}
	}

	if !hasUpper {
		return errors.New("password must contain uppercase letter")
	}

	if !hasLower {
		return errors.New("password must contain lowercase letter")
	}

	if !hasDigit {
		return errors.New("password must contain digit")
	}

	return nil
}

// Slugify converts a string to URL-friendly slug
func Slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimSpace(s)

	var result strings.Builder
	prevDash := false

	for _, c := range s {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			result.WriteRune(c)
			prevDash = false
		} else if c == ' ' || c == '-' || c == '_' {
			if !prevDash && result.Len() > 0 {
				result.WriteRune('-')
				prevDash = true
			}
		}
	}

	return strings.TrimSuffix(result.String(), "-")
}
