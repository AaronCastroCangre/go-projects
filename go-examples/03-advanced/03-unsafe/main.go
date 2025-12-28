// Package main demonstrates Go unsafe package
// WARNING: The unsafe package bypasses Go's type safety. Use with extreme caution!
package main

import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println("=== Go unsafe Package ===")
	fmt.Println("WARNING: unsafe operations can cause crashes and undefined behavior!")
	fmt.Println()

	// ===================
	// Size and Alignment
	// ===================
	fmt.Println("=== Size and Alignment ===")

	var i int
	var i8 int8
	var i16 int16
	var i32 int32
	var i64 int64
	var f32 float32
	var f64 float64
	var s string
	var sl []int
	var m map[string]int
	var ptr *int

	fmt.Printf("%-10s Size: %2d, Align: %d\n", "int", unsafe.Sizeof(i), unsafe.Alignof(i))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "int8", unsafe.Sizeof(i8), unsafe.Alignof(i8))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "int16", unsafe.Sizeof(i16), unsafe.Alignof(i16))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "int32", unsafe.Sizeof(i32), unsafe.Alignof(i32))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "int64", unsafe.Sizeof(i64), unsafe.Alignof(i64))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "float32", unsafe.Sizeof(f32), unsafe.Alignof(f32))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "float64", unsafe.Sizeof(f64), unsafe.Alignof(f64))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "string", unsafe.Sizeof(s), unsafe.Alignof(s))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "[]int", unsafe.Sizeof(sl), unsafe.Alignof(sl))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "map", unsafe.Sizeof(m), unsafe.Alignof(m))
	fmt.Printf("%-10s Size: %2d, Align: %d\n", "*int", unsafe.Sizeof(ptr), unsafe.Alignof(ptr))

	// ===================
	// Struct Layout
	// ===================
	fmt.Println("\n=== Struct Layout ===")

	// Padding example
	type Padded struct {
		a int8  // 1 byte
		b int64 // 8 bytes (needs 8-byte alignment, so 7 bytes padding after a)
		c int8  // 1 byte (7 bytes padding after to align struct)
	}

	// Better layout
	type Compact struct {
		b int64 // 8 bytes
		a int8  // 1 byte
		c int8  // 1 byte (6 bytes padding after to align struct)
	}

	fmt.Printf("Padded struct size: %d bytes\n", unsafe.Sizeof(Padded{}))
	fmt.Printf("Compact struct size: %d bytes\n", unsafe.Sizeof(Compact{}))

	// Field offsets
	type Example struct {
		a int32
		b int64
		c int16
	}

	fmt.Println("\nExample struct field offsets:")
	fmt.Printf("  a (int32) offset: %d\n", unsafe.Offsetof(Example{}.a))
	fmt.Printf("  b (int64) offset: %d\n", unsafe.Offsetof(Example{}.b))
	fmt.Printf("  c (int16) offset: %d\n", unsafe.Offsetof(Example{}.c))
	fmt.Printf("  Total size: %d\n", unsafe.Sizeof(Example{}))

	// ===================
	// Pointer Conversion
	// ===================
	fmt.Println("\n=== Pointer Conversion ===")

	// Convert int to float using unsafe (bit reinterpretation)
	var intVal int64 = 4614253070214989087 // Bits that represent 3.14 as float64
	floatPtr := (*float64)(unsafe.Pointer(&intVal))
	fmt.Printf("Int64 %d interpreted as float64: %f\n", intVal, *floatPtr)

	// Convert float to int (examine bits)
	var floatVal float64 = 3.14
	intPtr := (*int64)(unsafe.Pointer(&floatVal))
	fmt.Printf("Float64 %f bits as int64: %d\n", floatVal, *intPtr)

	// ===================
	// Accessing Struct Fields
	// ===================
	fmt.Println("\n=== Accessing Struct Fields by Offset ===")

	type Person struct {
		Age  int32
		Name string
	}

	p := Person{Age: 30, Name: "Alice"}

	// Access Age directly
	agePtr := (*int32)(unsafe.Pointer(&p))
	fmt.Printf("Age via unsafe: %d\n", *agePtr)

	// Access Name using offset
	nameOffset := unsafe.Offsetof(p.Name)
	namePtr := (*string)(unsafe.Pointer(uintptr(unsafe.Pointer(&p)) + nameOffset))
	fmt.Printf("Name via unsafe: %s\n", *namePtr)

	// ===================
	// Slice Header
	// ===================
	fmt.Println("\n=== Slice Header ===")

	slice := []int{1, 2, 3, 4, 5}
	sliceHeader := (*SliceHeader)(unsafe.Pointer(&slice))

	fmt.Printf("Slice: %v\n", slice)
	fmt.Printf("Data ptr: %v\n", sliceHeader.Data)
	fmt.Printf("Len: %d\n", sliceHeader.Len)
	fmt.Printf("Cap: %d\n", sliceHeader.Cap)

	// ===================
	// String Header
	// ===================
	fmt.Println("\n=== String Header ===")

	str := "Hello, World!"
	strHeader := (*StringHeader)(unsafe.Pointer(&str))

	fmt.Printf("String: %s\n", str)
	fmt.Printf("Data ptr: %v\n", strHeader.Data)
	fmt.Printf("Len: %d\n", strHeader.Len)

	// ===================
	// Zero-Copy String to Bytes
	// ===================
	fmt.Println("\n=== Zero-Copy Conversions ===")

	original := "Hello, unsafe!"
	bytes := StringToBytes(original)
	fmt.Printf("Original string: %s\n", original)
	fmt.Printf("As bytes: %v\n", bytes)

	// NOTE: Modifying bytes would be UNDEFINED BEHAVIOR!
	// Go strings are immutable, so modifying the underlying data is dangerous

	// ===================
	// Pointer Arithmetic
	// ===================
	fmt.Println("\n=== Pointer Arithmetic ===")

	arr := [5]int{10, 20, 30, 40, 50}
	ptr0 := &arr[0]

	// Access arr[2] using pointer arithmetic
	ptr2 := (*int)(unsafe.Pointer(uintptr(unsafe.Pointer(ptr0)) + 2*unsafe.Sizeof(arr[0])))
	fmt.Printf("arr[2] via pointer arithmetic: %d\n", *ptr2)

	// ===================
	// Memory Layout Demo
	// ===================
	fmt.Println("\n=== Memory Layout Demo ===")

	type Mixed struct {
		flag    bool
		counter int64
		name    string
		data    []byte
	}

	var mixed Mixed
	PrintStructLayout(mixed)

	// ===================
	// Best Practices
	// ===================
	fmt.Println("\n=== Best Practices ===")
	fmt.Println("1. Avoid unsafe unless absolutely necessary")
	fmt.Println("2. Keep unsafe code isolated and well-documented")
	fmt.Println("3. Never convert Pointer to uintptr in separate statements")
	fmt.Println("4. Don't store uintptr values (GC can't track them)")
	fmt.Println("5. Use -race flag to detect data races")
	fmt.Println("6. Profile before optimizing with unsafe")
}

// SliceHeader is the runtime representation of a slice
type SliceHeader struct {
	Data uintptr
	Len  int
	Cap  int
}

// StringHeader is the runtime representation of a string
type StringHeader struct {
	Data uintptr
	Len  int
}

// StringToBytes converts string to []byte without copying
// WARNING: The returned byte slice must not be modified!
func StringToBytes(s string) []byte {
	if s == "" {
		return nil
	}
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

// BytesToString converts []byte to string without copying
func BytesToString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return unsafe.String(&b[0], len(b))
}

// PrintStructLayout prints the memory layout of a struct
func PrintStructLayout(v interface{}) {
	fmt.Printf("Type: %T, Size: %d bytes\n", v, unsafe.Sizeof(v))
}

// GetFieldPointer gets a pointer to a struct field by offset
func GetFieldPointer(structPtr unsafe.Pointer, offset uintptr) unsafe.Pointer {
	return unsafe.Pointer(uintptr(structPtr) + offset)
}

// IntToFloat reinterprets int64 bits as float64
func IntToFloat(i int64) float64 {
	return *(*float64)(unsafe.Pointer(&i))
}

// FloatToInt reinterprets float64 bits as int64
func FloatToInt(f float64) int64 {
	return *(*int64)(unsafe.Pointer(&f))
}

// Sizeof returns the size of type T
func Sizeof[T any]() uintptr {
	var v T
	return unsafe.Sizeof(v)
}

// Alignof returns the alignment of type T
func Alignof[T any]() uintptr {
	var v T
	return unsafe.Alignof(v)
}
