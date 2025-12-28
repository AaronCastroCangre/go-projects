package main

import (
	"reflect"
	"testing"
)

type TestPerson struct {
	Name  string `json:"name" validate:"required"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func TestStructToMap(t *testing.T) {
	person := TestPerson{Name: "Alice", Age: 30, Email: "alice@example.com"}
	result := StructToMap(person)

	if result["Name"] != "Alice" {
		t.Errorf("Name = %v; want Alice", result["Name"])
	}

	if result["Age"] != 30 {
		t.Errorf("Age = %v; want 30", result["Age"])
	}

	if result["Email"] != "alice@example.com" {
		t.Errorf("Email = %v; want alice@example.com", result["Email"])
	}
}

func TestFillStruct(t *testing.T) {
	data := map[string]interface{}{
		"Name":  "Bob",
		"Age":   25,
		"Email": "bob@example.com",
	}

	var person TestPerson
	FillStruct(&person, data)

	if person.Name != "Bob" {
		t.Errorf("Name = %q; want Bob", person.Name)
	}

	if person.Age != 25 {
		t.Errorf("Age = %d; want 25", person.Age)
	}

	if person.Email != "bob@example.com" {
		t.Errorf("Email = %q; want bob@example.com", person.Email)
	}
}

func TestGetFieldByTag(t *testing.T) {
	person := TestPerson{Name: "Charlie", Age: 35}

	// Find by json tag
	value, found := GetFieldByTag(person, "json", "name")
	if !found {
		t.Error("expected to find field with json:name tag")
	}
	if value != "Charlie" {
		t.Errorf("value = %v; want Charlie", value)
	}

	// Not found
	_, found = GetFieldByTag(person, "json", "nonexistent")
	if found {
		t.Error("should not find nonexistent tag")
	}
}

func TestHasMethod(t *testing.T) {
	calc := Calculator{}

	if !HasMethod(calc, "Add") {
		t.Error("Calculator should have Add method")
	}

	if !HasMethod(calc, "Multiply") {
		t.Error("Calculator should have Multiply method")
	}

	if HasMethod(calc, "Divide") {
		t.Error("Calculator should not have Divide method")
	}
}

func TestCallMethod(t *testing.T) {
	calc := Calculator{}

	results := CallMethod(calc, "Add", 3, 5)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0] != 8 {
		t.Errorf("Add(3, 5) = %v; want 8", results[0])
	}

	results = CallMethod(calc, "Multiply", 4, 5)
	if results[0] != 20 {
		t.Errorf("Multiply(4, 5) = %v; want 20", results[0])
	}
}

func TestCallMethodNotFound(t *testing.T) {
	calc := Calculator{}

	results := CallMethod(calc, "NonExistent")
	if results != nil {
		t.Error("expected nil for non-existent method")
	}
}

func TestIsZero(t *testing.T) {
	tests := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"zero int", 0, true},
		{"non-zero int", 42, false},
		{"empty string", "", true},
		{"non-empty string", "hello", false},
		{"nil slice", []int(nil), true},
		{"empty slice", []int{}, false},
		{"zero struct", TestPerson{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsZero(tt.value)
			if result != tt.expected {
				t.Errorf("IsZero(%v) = %t; want %t", tt.value, result, tt.expected)
			}
		})
	}
}

func TestCopyStruct(t *testing.T) {
	original := TestPerson{Name: "Original", Age: 30, Email: "original@test.com"}

	copied := CopyStruct(original).(TestPerson)

	if !reflect.DeepEqual(original, copied) {
		t.Errorf("copied struct does not equal original")
	}

	// Modify copied, original should be unchanged
	copied.Name = "Modified"
	if original.Name == "Modified" {
		t.Error("modifying copy should not affect original")
	}
}

func TestValidateRequired(t *testing.T) {
	// Missing required field
	person := TestPerson{Age: 30}
	errors := ValidateRequired(person)

	if len(errors) != 1 {
		t.Errorf("expected 1 error, got %d", len(errors))
	}

	// All required fields present
	person = TestPerson{Name: "Test", Age: 30}
	errors = ValidateRequired(person)

	if len(errors) != 0 {
		t.Errorf("expected 0 errors, got %d: %v", len(errors), errors)
	}
}

func TestReflectValueModification(t *testing.T) {
	num := 10

	v := reflect.ValueOf(&num).Elem()
	if !v.CanSet() {
		t.Error("should be able to set value through pointer")
	}

	v.SetInt(20)
	if num != 20 {
		t.Errorf("num = %d; want 20", num)
	}
}

func TestReflectKind(t *testing.T) {
	tests := []struct {
		value    interface{}
		expected reflect.Kind
	}{
		{42, reflect.Int},
		{3.14, reflect.Float64},
		{"hello", reflect.String},
		{true, reflect.Bool},
		{[]int{}, reflect.Slice},
		{map[string]int{}, reflect.Map},
		{TestPerson{}, reflect.Struct},
		{&TestPerson{}, reflect.Ptr},
	}

	for _, tt := range tests {
		kind := reflect.TypeOf(tt.value).Kind()
		if kind != tt.expected {
			t.Errorf("Kind of %T = %v; want %v", tt.value, kind, tt.expected)
		}
	}
}

func TestReflectCreateValue(t *testing.T) {
	// Create new int
	intType := reflect.TypeOf(0)
	newInt := reflect.New(intType)
	newInt.Elem().SetInt(42)

	if newInt.Elem().Interface().(int) != 42 {
		t.Error("failed to create and set int")
	}

	// Create new slice
	sliceType := reflect.SliceOf(reflect.TypeOf(0))
	newSlice := reflect.MakeSlice(sliceType, 3, 5)

	if newSlice.Len() != 3 {
		t.Errorf("slice len = %d; want 3", newSlice.Len())
	}

	if newSlice.Cap() != 5 {
		t.Errorf("slice cap = %d; want 5", newSlice.Cap())
	}
}

func TestReflectCreateMap(t *testing.T) {
	mapType := reflect.MapOf(reflect.TypeOf(""), reflect.TypeOf(0))
	newMap := reflect.MakeMap(mapType)

	newMap.SetMapIndex(reflect.ValueOf("one"), reflect.ValueOf(1))
	newMap.SetMapIndex(reflect.ValueOf("two"), reflect.ValueOf(2))

	if newMap.Len() != 2 {
		t.Errorf("map len = %d; want 2", newMap.Len())
	}

	value := newMap.MapIndex(reflect.ValueOf("one"))
	if value.Interface().(int) != 1 {
		t.Errorf("map[one] = %v; want 1", value.Interface())
	}
}

func TestDeepEqual(t *testing.T) {
	s1 := []int{1, 2, 3}
	s2 := []int{1, 2, 3}
	s3 := []int{1, 2, 4}

	if !reflect.DeepEqual(s1, s2) {
		t.Error("s1 and s2 should be equal")
	}

	if reflect.DeepEqual(s1, s3) {
		t.Error("s1 and s3 should not be equal")
	}
}

// Benchmark

func BenchmarkStructToMap(b *testing.B) {
	person := TestPerson{Name: "Test", Age: 30, Email: "test@example.com"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		StructToMap(person)
	}
}

func BenchmarkFillStruct(b *testing.B) {
	data := map[string]interface{}{
		"Name":  "Test",
		"Age":   30,
		"Email": "test@example.com",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var person TestPerson
		FillStruct(&person, data)
	}
}

func BenchmarkCallMethod(b *testing.B) {
	calc := Calculator{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CallMethod(calc, "Add", 3, 5)
	}
}
