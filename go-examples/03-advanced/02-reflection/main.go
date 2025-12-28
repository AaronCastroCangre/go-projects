// Package main demonstrates Go reflection
package main

import (
	"fmt"
	"reflect"
	"strings"
)

func main() {
	// ===================
	// Basic Reflection
	// ===================
	fmt.Println("=== Basic Reflection ===")

	x := 42
	t := reflect.TypeOf(x)
	v := reflect.ValueOf(x)

	fmt.Printf("Type: %v\n", t)
	fmt.Printf("Kind: %v\n", t.Kind())
	fmt.Printf("Value: %v\n", v)
	fmt.Printf("Interface: %v\n", v.Interface())

	// ===================
	// Type Information
	// ===================
	fmt.Println("\n=== Type Information ===")

	examineType(42)
	examineType("hello")
	examineType(3.14)
	examineType([]int{1, 2, 3})
	examineType(map[string]int{"a": 1})

	// ===================
	// Struct Reflection
	// ===================
	fmt.Println("\n=== Struct Reflection ===")

	type Person struct {
		Name    string `json:"name" validate:"required"`
		Age     int    `json:"age" validate:"min=0,max=150"`
		Email   string `json:"email,omitempty"`
		private string // unexported field
	}

	p := Person{Name: "Alice", Age: 30, Email: "alice@example.com"}
	inspectStruct(p)

	// ===================
	// Reading Struct Tags
	// ===================
	fmt.Println("\n=== Struct Tags ===")

	t = reflect.TypeOf(p)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		fmt.Printf("Field: %s\n", field.Name)
		fmt.Printf("  json: %s\n", field.Tag.Get("json"))
		fmt.Printf("  validate: %s\n", field.Tag.Get("validate"))
	}

	// ===================
	// Modifying Values
	// ===================
	fmt.Println("\n=== Modifying Values ===")

	num := 10
	fmt.Printf("Before: %d\n", num)

	// Must use pointer to modify
	v = reflect.ValueOf(&num).Elem()
	if v.CanSet() {
		v.SetInt(20)
	}
	fmt.Printf("After: %d\n", num)

	// Modify struct field
	type Config struct {
		Host string
		Port int
	}

	cfg := Config{Host: "localhost", Port: 8080}
	fmt.Printf("Before: %+v\n", cfg)

	v = reflect.ValueOf(&cfg).Elem()
	hostField := v.FieldByName("Host")
	if hostField.CanSet() {
		hostField.SetString("127.0.0.1")
	}
	fmt.Printf("After: %+v\n", cfg)

	// ===================
	// Calling Methods
	// ===================
	fmt.Println("\n=== Calling Methods ===")

	calculator := Calculator{}
	v = reflect.ValueOf(calculator)

	// Get method by name
	addMethod := v.MethodByName("Add")
	args := []reflect.Value{reflect.ValueOf(3), reflect.ValueOf(5)}
	results := addMethod.Call(args)

	fmt.Printf("Calculator.Add(3, 5) = %v\n", results[0].Interface())

	// ===================
	// Creating Values
	// ===================
	fmt.Println("\n=== Creating Values ===")

	// Create new int
	intType := reflect.TypeOf(0)
	newInt := reflect.New(intType)
	newInt.Elem().SetInt(42)
	fmt.Printf("New int: %v\n", newInt.Elem().Interface())

	// Create new struct
	personType := reflect.TypeOf(Person{})
	newPerson := reflect.New(personType)
	newPerson.Elem().FieldByName("Name").SetString("Bob")
	newPerson.Elem().FieldByName("Age").SetInt(25)
	fmt.Printf("New person: %+v\n", newPerson.Elem().Interface())

	// Create slice
	sliceType := reflect.SliceOf(reflect.TypeOf(0))
	newSlice := reflect.MakeSlice(sliceType, 0, 10)
	newSlice = reflect.Append(newSlice, reflect.ValueOf(1))
	newSlice = reflect.Append(newSlice, reflect.ValueOf(2))
	fmt.Printf("New slice: %v\n", newSlice.Interface())

	// Create map
	mapType := reflect.MapOf(reflect.TypeOf(""), reflect.TypeOf(0))
	newMap := reflect.MakeMap(mapType)
	newMap.SetMapIndex(reflect.ValueOf("one"), reflect.ValueOf(1))
	newMap.SetMapIndex(reflect.ValueOf("two"), reflect.ValueOf(2))
	fmt.Printf("New map: %v\n", newMap.Interface())

	// ===================
	// Type Comparison
	// ===================
	fmt.Println("\n=== Type Comparison ===")

	var a int = 10
	var b int = 20
	var c float64 = 10.0

	fmt.Printf("a and b same type: %t\n", reflect.TypeOf(a) == reflect.TypeOf(b))
	fmt.Printf("a and c same type: %t\n", reflect.TypeOf(a) == reflect.TypeOf(c))

	// ===================
	// Function Reflection
	// ===================
	fmt.Println("\n=== Function Reflection ===")

	fn := func(a, b int) int { return a + b }
	fnType := reflect.TypeOf(fn)

	fmt.Printf("Function type: %v\n", fnType)
	fmt.Printf("Num inputs: %d\n", fnType.NumIn())
	fmt.Printf("Num outputs: %d\n", fnType.NumOut())
	fmt.Printf("Input 0 type: %v\n", fnType.In(0))
	fmt.Printf("Output 0 type: %v\n", fnType.Out(0))

	// Call function
	fnValue := reflect.ValueOf(fn)
	result := fnValue.Call([]reflect.Value{reflect.ValueOf(3), reflect.ValueOf(4)})
	fmt.Printf("fn(3, 4) = %v\n", result[0].Interface())

	// ===================
	// Practical Examples
	// ===================
	fmt.Println("\n=== Practical Examples ===")

	// Deep equal
	s1 := []int{1, 2, 3}
	s2 := []int{1, 2, 3}
	s3 := []int{1, 2, 4}

	fmt.Printf("DeepEqual(s1, s2): %t\n", reflect.DeepEqual(s1, s2))
	fmt.Printf("DeepEqual(s1, s3): %t\n", reflect.DeepEqual(s1, s3))

	// Struct to map
	person := Person{Name: "Charlie", Age: 35, Email: "charlie@example.com"}
	m := StructToMap(person)
	fmt.Printf("StructToMap: %v\n", m)

	// Fill struct from map
	data := map[string]interface{}{
		"Name":  "David",
		"Age":   40,
		"Email": "david@example.com",
	}
	var newP Person
	FillStruct(&newP, data)
	fmt.Printf("FillStruct: %+v\n", newP)
}

// examineType prints type information
func examineType(v interface{}) {
	t := reflect.TypeOf(v)
	fmt.Printf("Type: %-15v Kind: %-10v Size: %d bytes\n",
		t, t.Kind(), t.Size())
}

// inspectStruct prints struct field information
func inspectStruct(v interface{}) {
	t := reflect.TypeOf(v)
	val := reflect.ValueOf(v)

	fmt.Printf("Struct: %s\n", t.Name())

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := val.Field(i)

		if field.PkgPath != "" {
			// Unexported field
			fmt.Printf("  %s (unexported)\n", field.Name)
			continue
		}

		fmt.Printf("  %s: %v (%v)\n", field.Name, value.Interface(), field.Type)
	}
}

// Calculator for method reflection demo
type Calculator struct{}

// Add adds two numbers
func (Calculator) Add(a, b int) int {
	return a + b
}

// Multiply multiplies two numbers
func (Calculator) Multiply(a, b int) int {
	return a * b
}

// StructToMap converts a struct to map[string]interface{}
func StructToMap(v interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	val := reflect.ValueOf(v)
	typ := reflect.TypeOf(v)

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" {
			continue // Skip unexported
		}
		result[field.Name] = val.Field(i).Interface()
	}

	return result
}

// FillStruct fills a struct from a map
func FillStruct(ptr interface{}, data map[string]interface{}) {
	val := reflect.ValueOf(ptr).Elem()
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		if value, ok := data[field.Name]; ok {
			fieldVal := val.Field(i)
			if fieldVal.CanSet() {
				fieldVal.Set(reflect.ValueOf(value))
			}
		}
	}
}

// GetFieldByTag finds a field by its tag value
func GetFieldByTag(v interface{}, tagName, tagValue string) (interface{}, bool) {
	val := reflect.ValueOf(v)
	typ := reflect.TypeOf(v)

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		if field.Tag.Get(tagName) == tagValue {
			return val.Field(i).Interface(), true
		}
	}

	return nil, false
}

// HasMethod checks if a type has a method
func HasMethod(v interface{}, methodName string) bool {
	val := reflect.ValueOf(v)
	return val.MethodByName(methodName).IsValid()
}

// CallMethod calls a method by name
func CallMethod(v interface{}, methodName string, args ...interface{}) []interface{} {
	val := reflect.ValueOf(v)
	method := val.MethodByName(methodName)

	if !method.IsValid() {
		return nil
	}

	// Convert args to reflect.Value
	reflectArgs := make([]reflect.Value, len(args))
	for i, arg := range args {
		reflectArgs[i] = reflect.ValueOf(arg)
	}

	// Call method
	results := method.Call(reflectArgs)

	// Convert results back
	output := make([]interface{}, len(results))
	for i, r := range results {
		output[i] = r.Interface()
	}

	return output
}

// IsZero checks if a value is the zero value for its type
func IsZero(v interface{}) bool {
	val := reflect.ValueOf(v)
	return val.IsZero()
}

// CopyStruct creates a copy of a struct
func CopyStruct(src interface{}) interface{} {
	val := reflect.ValueOf(src)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	// Create new instance
	newVal := reflect.New(val.Type()).Elem()

	// Copy fields
	for i := 0; i < val.NumField(); i++ {
		if newVal.Field(i).CanSet() {
			newVal.Field(i).Set(val.Field(i))
		}
	}

	return newVal.Interface()
}

// ValidateRequired checks for required fields (with validate:"required" tag)
func ValidateRequired(v interface{}) []string {
	var errors []string
	val := reflect.ValueOf(v)
	typ := reflect.TypeOf(v)

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("validate")

		if strings.Contains(tag, "required") {
			if val.Field(i).IsZero() {
				errors = append(errors, fmt.Sprintf("%s is required", field.Name))
			}
		}
	}

	return errors
}
