package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"fmt"
)

// ===================
// Basic Unit Tests
// ===================

func TestAdd(t *testing.T) {
	result := Add(2, 3)
	if result != 5 {
		t.Errorf("Add(2, 3) = %d; want 5", result)
	}
}

func TestSubtract(t *testing.T) {
	result := Subtract(5, 3)
	if result != 2 {
		t.Errorf("Subtract(5, 3) = %d; want 2", result)
	}
}

// ===================
// Table-Driven Tests
// ===================

func TestMultiply(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"positive numbers", 3, 4, 12},
		{"with zero", 5, 0, 0},
		{"negative numbers", -2, 3, -6},
		{"both negative", -2, -3, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Multiply(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("Multiply(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	tests := []struct {
		name      string
		a, b      int
		expected  int
		expectErr bool
	}{
		{"simple division", 10, 2, 5, false},
		{"integer division", 7, 3, 2, false},
		{"division by zero", 10, 0, 0, true},
		{"negative dividend", -10, 2, -5, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Divide(tt.a, tt.b)

			if tt.expectErr {
				if err == nil {
					t.Error("expected error but got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result != tt.expected {
					t.Errorf("Divide(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
				}
			}
		})
	}
}

// ===================
// Subtests
// ===================

func TestMax(t *testing.T) {
	t.Run("first larger", func(t *testing.T) {
		result := Max(5, 3)
		if result != 5 {
			t.Errorf("Max(5, 3) = %d; want 5", result)
		}
	})

	t.Run("second larger", func(t *testing.T) {
		result := Max(3, 5)
		if result != 5 {
			t.Errorf("Max(3, 5) = %d; want 5", result)
		}
	})

	t.Run("equal", func(t *testing.T) {
		result := Max(4, 4)
		if result != 4 {
			t.Errorf("Max(4, 4) = %d; want 4", result)
		}
	})
}

// ===================
// Test Helpers
// ===================

func TestReverse(t *testing.T) {
	testCases := []struct {
		input, expected string
	}{
		{"hello", "olleh"},
		{"", ""},
		{"a", "a"},
		{"ab", "ba"},
		{"Hello, 世界", "界世 ,olleH"},
	}

	for _, tc := range testCases {
		assertReverse(t, tc.input, tc.expected)
	}
}

func assertReverse(t *testing.T, input, expected string) {
	t.Helper() // Marks as helper function
	result := Reverse(input)
	if result != expected {
		t.Errorf("Reverse(%q) = %q; want %q", input, result, expected)
	}
}

// ===================
// Testing Panics
// ===================

func TestPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic but did not get one")
		}
	}()

	// This should panic
	panicFunc()
}

func panicFunc() {
	panic("test panic")
}

// ===================
// Parallel Tests
// ===================

func TestParallel(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{"abs of positive", 5, 5},
		{"abs of negative", -5, 5},
		{"abs of zero", 0, 0},
	}

	for _, tt := range tests {
		tt := tt // Capture range variable
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // Run in parallel

			result := Abs(tt.input)
			if result != tt.want {
				t.Errorf("Abs(%d) = %d; want %d", tt.input, result, tt.want)
			}
		})
	}
}

// ===================
// Mocking
// ===================

// MockUserRepository is a mock implementation
type MockUserRepository struct {
	users      map[int]*User
	saveCalled bool
	saveError  error
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users: make(map[int]*User),
	}
}

func (m *MockUserRepository) FindByID(id int) (*User, error) {
	user, ok := m.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (m *MockUserRepository) Save(user *User) error {
	m.saveCalled = true
	if m.saveError != nil {
		return m.saveError
	}
	user.ID = len(m.users) + 1
	m.users[user.ID] = user
	return nil
}

func (m *MockUserRepository) Delete(id int) error {
	delete(m.users, id)
	return nil
}

func TestUserService_GetUser(t *testing.T) {
	repo := NewMockUserRepository()
	repo.users[1] = &User{ID: 1, Name: "Alice", Email: "alice@example.com"}

	service := NewUserService(repo)

	t.Run("valid ID", func(t *testing.T) {
		user, err := service.GetUser(1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if user.Name != "Alice" {
			t.Errorf("user.Name = %q; want Alice", user.Name)
		}
	})

	t.Run("invalid ID", func(t *testing.T) {
		_, err := service.GetUser(0)
		if err == nil {
			t.Error("expected error for invalid ID")
		}
	})

	t.Run("not found", func(t *testing.T) {
		_, err := service.GetUser(999)
		if err == nil {
			t.Error("expected error for non-existent user")
		}
	})
}

func TestUserService_CreateUser(t *testing.T) {
	repo := NewMockUserRepository()
	service := NewUserService(repo)

	t.Run("valid user", func(t *testing.T) {
		user, err := service.CreateUser("Bob", "bob@example.com")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if user.Name != "Bob" {
			t.Errorf("user.Name = %q; want Bob", user.Name)
		}
		if !repo.saveCalled {
			t.Error("expected Save to be called")
		}
	})

	t.Run("empty name", func(t *testing.T) {
		_, err := service.CreateUser("", "test@example.com")
		if err == nil {
			t.Error("expected error for empty name")
		}
	})

	t.Run("empty email", func(t *testing.T) {
		_, err := service.CreateUser("Test", "")
		if err == nil {
			t.Error("expected error for empty email")
		}
	})
}

// ===================
// HTTP Testing
// ===================

func TestHTTPHandler(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	})

	req := httptest.NewRequest("GET", "/hello", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d; want %d", resp.StatusCode, http.StatusOK)
	}

	if string(body) != "Hello, World!" {
		t.Errorf("body = %q; want 'Hello, World!'", string(body))
	}
}

// MockHTTPClient for API testing
type MockHTTPClient struct {
	response *http.Response
	err      error
}

func (m *MockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.response, nil
}

func TestAPIClient_Get(t *testing.T) {
	t.Run("successful request", func(t *testing.T) {
		mockClient := &MockHTTPClient{
			response: &http.Response{
				StatusCode: 200,
				Body:       io.NopCloser(bytes.NewBufferString("test response")),
			},
		}

		client := NewAPIClient(mockClient, "http://example.com")
		result, err := client.Get("/test")

		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if result != "test response" {
			t.Errorf("result = %q; want 'test response'", result)
		}
	})

	t.Run("error response", func(t *testing.T) {
		mockClient := &MockHTTPClient{
			err: errors.New("network error"),
		}

		client := NewAPIClient(mockClient, "http://example.com")
		_, err := client.Get("/test")

		if err == nil {
			t.Error("expected error")
		}
	})
}

// ===================
// Time Testing with Mock
// ===================

type MockClock struct {
	time time.Time
}

func (m MockClock) Now() time.Time {
	return m.time
}

func TestGreeting_Get(t *testing.T) {
	tests := []struct {
		name     string
		hour     int
		expected string
	}{
		{"morning", 8, "Good morning"},
		{"afternoon", 14, "Good afternoon"},
		{"evening", 20, "Good evening"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clock := MockClock{time: time.Date(2025, 1, 1, tt.hour, 0, 0, 0, time.UTC)}
			greeting := NewGreeting(clock)

			result := greeting.Get()
			if result != tt.expected {
				t.Errorf("Get() at hour %d = %q; want %q", tt.hour, result, tt.expected)
			}
		})
	}
}

// ===================
// Validation Tests
// ===================

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		email   string
		wantErr bool
	}{
		{"test@example.com", false},
		{"user@domain.org", false},
		{"", true},
		{"invalid", true},
		{"@invalid.com", true},
		{"user@", true},
		{"user@domain", true},
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			err := ValidateEmail(tt.email)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateEmail(%q) error = %v; wantErr %v", tt.email, err, tt.wantErr)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"valid", "Password123", false},
		{"too short", "Pass1", true},
		{"no uppercase", "password123", true},
		{"no lowercase", "PASSWORD123", true},
		{"no digit", "PasswordABC", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePassword(tt.password)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidatePassword(%q) error = %v; wantErr %v", tt.password, err, tt.wantErr)
			}
		})
	}
}

func TestSlugify(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello World", "hello-world"},
		{"  Multiple   Spaces  ", "multiple-spaces"},
		{"Already-slugified", "already-slugified"},
		{"Special!@#Characters", "specialcharacters"},
		{"123 Numbers", "123-numbers"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := Slugify(tt.input)
			if result != tt.expected {
				t.Errorf("Slugify(%q) = %q; want %q", tt.input, result, tt.expected)
			}
		})
	}
}

// ===================
// Benchmarks
// ===================

func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(100, 200)
	}
}

func BenchmarkReverse(b *testing.B) {
	s := "Hello, World!"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Reverse(s)
	}
}

func BenchmarkFibonacci(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fibonacci(20)
	}
}

func BenchmarkSlugify(b *testing.B) {
	input := "Hello World This Is A Test String"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Slugify(input)
	}
}

// ===================
// Examples
// ===================

func ExampleAdd() {
	result := Add(2, 3)
	fmt.Println(result)
	// Output: 5
}

func ExampleReverse() {
	result := Reverse("hello")
	fmt.Println(result)
	// Output: olleh
}

func ExampleIsPalindrome() {
	fmt.Println(IsPalindrome("radar"))
	fmt.Println(IsPalindrome("hello"))
	// Output:
	// true
	// false
}

// ===================
// Fuzz Testing (Go 1.18+)
// ===================

func FuzzReverse(f *testing.F) {
	// Seed corpus
	f.Add("hello")
	f.Add("世界")
	f.Add("")

	f.Fuzz(func(t *testing.T, s string) {
		reversed := Reverse(s)
		doubleReversed := Reverse(reversed)

		if s != doubleReversed {
			t.Errorf("Reverse(Reverse(%q)) = %q", s, doubleReversed)
		}
	})
}

func FuzzSlugify(f *testing.F) {
	f.Add("Hello World")
	f.Add("Test 123")

	f.Fuzz(func(t *testing.T, s string) {
		result := Slugify(s)

		// Slug should only contain allowed characters
		for _, c := range result {
			if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
				t.Errorf("Slugify(%q) contains invalid character: %c", s, c)
			}
		}

		// Should not start or end with dash
		if strings.HasPrefix(result, "-") || strings.HasSuffix(result, "-") {
			t.Errorf("Slugify(%q) = %q starts or ends with dash", s, result)
		}
	})
}
