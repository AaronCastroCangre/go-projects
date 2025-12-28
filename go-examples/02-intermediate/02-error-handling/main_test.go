package main

import (
	"fmt"
	"errors"
	"testing"
)

func TestDivide(t *testing.T) {
	tests := []struct {
		a, b     float64
		expected float64
		wantErr  bool
	}{
		{10, 2, 5, false},
		{0, 5, 0, false},
		{-10, 2, -5, false},
		{10, 0, 0, true},
	}

	for _, tt := range tests {
		result, err := Divide(tt.a, tt.b)

		if tt.wantErr && err == nil {
			t.Errorf("Divide(%f, %f) expected error, got nil", tt.a, tt.b)
		}

		if !tt.wantErr && err != nil {
			t.Errorf("Divide(%f, %f) unexpected error: %v", tt.a, tt.b, err)
		}

		if !tt.wantErr && result != tt.expected {
			t.Errorf("Divide(%f, %f) = %f; want %f", tt.a, tt.b, result, tt.expected)
		}
	}
}

func TestParsePositiveInt(t *testing.T) {
	// Valid input
	n, err := ParsePositiveInt("42")
	if err != nil {
		t.Errorf("ParsePositiveInt(\"42\") unexpected error: %v", err)
	}
	if n != 42 {
		t.Errorf("ParsePositiveInt(\"42\") = %d; want 42", n)
	}

	// Invalid string
	_, err = ParsePositiveInt("abc")
	if err == nil {
		t.Error("ParsePositiveInt(\"abc\") expected error")
	}

	// Negative number
	_, err = ParsePositiveInt("-5")
	if err == nil {
		t.Error("ParsePositiveInt(\"-5\") expected error")
	}

	// Check for ValidationError
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Error("Expected ValidationError for negative number")
	}
}

func TestFetchUser(t *testing.T) {
	// Valid user
	user, err := FetchUser(1)
	if err != nil {
		t.Errorf("FetchUser(1) unexpected error: %v", err)
	}
	if user.ID != 1 {
		t.Errorf("FetchUser(1).ID = %d; want 1", user.ID)
	}

	// Invalid ID
	_, err = FetchUser(0)
	if err == nil {
		t.Error("FetchUser(0) expected error")
	}

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Error("Expected ValidationError for invalid ID")
	}

	// Not found
	_, err = FetchUser(999)
	if !errors.Is(err, ErrNotFound) {
		t.Error("FetchUser(999) expected ErrNotFound")
	}

	// Database error
	_, err = FetchUser(666)
	var dbErr *DatabaseError
	if !errors.As(err, &dbErr) {
		t.Error("FetchUser(666) expected DatabaseError")
	}
}

func TestValidationError(t *testing.T) {
	err := &ValidationError{Field: "email", Message: "invalid format"}

	errStr := err.Error()
	if errStr == "" {
		t.Error("ValidationError.Error() should not be empty")
	}

	// Check interface satisfaction
	var e error = err
	_ = e
}

func TestHTTPError(t *testing.T) {
	// Without cause
	err := &HTTPError{StatusCode: 404, Message: "Not Found"}
	if err.Unwrap() != nil {
		t.Error("HTTPError without cause should have nil Unwrap")
	}

	// With cause
	cause := errors.New("underlying error")
	err = &HTTPError{StatusCode: 500, Message: "Server Error", Cause: cause}

	if err.Unwrap() != cause {
		t.Error("HTTPError.Unwrap() should return cause")
	}

	if !errors.Is(err, cause) {
		t.Error("errors.Is should find cause through Unwrap")
	}
}

func TestDatabaseError(t *testing.T) {
	cause := errors.New("connection refused")
	err := &DatabaseError{
		Operation: "INSERT",
		Table:     "users",
		Err:       cause,
	}

	if err.Unwrap() != cause {
		t.Error("DatabaseError.Unwrap() should return underlying error")
	}

	errStr := err.Error()
	if errStr == "" {
		t.Error("DatabaseError.Error() should not be empty")
	}
}

func TestSafeExecute(t *testing.T) {
	// Panic case
	err := SafeExecute(func() {
		panic("test panic")
	})

	if err == nil {
		t.Error("SafeExecute should return error on panic")
	}

	// Normal case
	err = SafeExecute(func() {
		// No panic
	})

	if err != nil {
		t.Errorf("SafeExecute should return nil on success, got %v", err)
	}
}

func TestMustParse(t *testing.T) {
	// Valid input
	n := MustParse("42")
	if n != 42 {
		t.Errorf("MustParse(\"42\") = %d; want 42", n)
	}

	// Invalid input should panic
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustParse(\"invalid\") should panic")
		}
	}()
	MustParse("invalid")
}

func TestValidateUser(t *testing.T) {
	// All invalid
	errs := ValidateUser("", -5, "invalid")
	if len(errs) != 3 {
		t.Errorf("ValidateUser with all invalid got %d errors; want 3", len(errs))
	}

	// All valid
	errs = ValidateUser("John", 25, "john@example.com")
	if len(errs) != 0 {
		t.Errorf("ValidateUser with all valid got %d errors; want 0", len(errs))
	}

	// Partial invalid
	errs = ValidateUser("John", -1, "john@example.com")
	if len(errs) != 1 {
		t.Errorf("ValidateUser with one invalid got %d errors; want 1", len(errs))
	}
}

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		email    string
		expected bool
	}{
		{"test@example.com", true},
		{"a@b", true},
		{"invalid", false},
		{"@invalid", false},
		{"invalid@", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isValidEmail(tt.email)
		if result != tt.expected {
			t.Errorf("isValidEmail(%q) = %t; want %t", tt.email, result, tt.expected)
		}
	}
}

func TestSentinelErrors(t *testing.T) {
	// Verify sentinel errors are distinct
	if errors.Is(ErrNotFound, ErrInvalidInput) {
		t.Error("ErrNotFound should not equal ErrInvalidInput")
	}

	if errors.Is(ErrUnauthorized, ErrTimeout) {
		t.Error("ErrUnauthorized should not equal ErrTimeout")
	}
}

func TestResult(t *testing.T) {
	// Successful result
	r := NewResult(42, nil)
	if !r.IsOk() {
		t.Error("Result with nil error should be Ok")
	}
	if r.Unwrap() != 42 {
		t.Errorf("Result.Unwrap() = %v; want 42", r.Unwrap())
	}

	// Error result
	r = NewResult(nil, errors.New("test error"))
	if r.IsOk() {
		t.Error("Result with error should not be Ok")
	}

	// Unwrap should panic on error
	defer func() {
		if recover() == nil {
			t.Error("Result.Unwrap() on error should panic")
		}
	}()
	r.Unwrap()
}

func TestErrorWrapping(t *testing.T) {
	// Read non-existent file
	_, err := readFile("/nonexistent/file.txt")
	if err == nil {
		t.Error("readFile should return error for non-existent file")
	}

	// Error chain should be preserved
	_, err = parseConfig("/nonexistent/config.yaml")
	if err == nil {
		t.Error("parseConfig should return error")
	}
}

// Benchmark
func BenchmarkErrorCreation(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = errors.New("benchmark error")
	}
}

func BenchmarkErrorWrapping(b *testing.B) {
	base := errors.New("base error")
	for i := 0; i < b.N; i++ {
		_ = fmt.Errorf("wrapped: %w", base)
	}
}
