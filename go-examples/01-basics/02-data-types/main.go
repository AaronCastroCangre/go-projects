// Package main demonstrates Go data types
package main

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"unsafe"
)

func main() {
	// ===================
	// Numeric Types
	// ===================
	fmt.Println("=== Numeric Types ===")

	// Integers - signed
	var i8 int8 = 127                  // -128 to 127
	var i16 int16 = 32767              // -32768 to 32767
	var i32 int32 = 2147483647         // -2^31 to 2^31-1
	var i64 int64 = 9223372036854775807 // -2^63 to 2^63-1
	var i int = 42                      // Platform dependent (32 or 64 bit)

	fmt.Printf("int8: %d, int16: %d, int32: %d\n", i8, i16, i32)
	fmt.Printf("int64: %d, int: %d\n", i64, i)

	// Integers - unsigned
	var u8 uint8 = 255                    // 0 to 255 (alias: byte)
	var u16 uint16 = 65535                // 0 to 65535
	var u32 uint32 = 4294967295           // 0 to 2^32-1
	var u64 uint64 = 18446744073709551615 // 0 to 2^64-1
	var u uint = 42                        // Platform dependent

	fmt.Printf("uint8: %d, uint16: %d, uint32: %d\n", u8, u16, u32)
	fmt.Printf("uint64: %d, uint: %d\n", u64, u)

	// Floating point
	var f32 float32 = 3.14159
	var f64 float64 = 3.141592653589793

	fmt.Printf("float32: %f, float64: %.15f\n", f32, f64)
	fmt.Printf("Max float32: %e, Max float64: %e\n", math.MaxFloat32, math.MaxFloat64)

	// Complex numbers
	var c64 complex64 = 1 + 2i
	var c128 complex128 = 3 + 4i

	fmt.Printf("complex64: %v, complex128: %v\n", c64, c128)
	fmt.Printf("Real: %f, Imag: %f\n", real(c128), imag(c128))

	// ===================
	// Boolean Type
	// ===================
	fmt.Println("\n=== Boolean Type ===")

	var isActive bool = true
	var isDeleted bool = false

	fmt.Printf("isActive: %t, isDeleted: %t\n", isActive, isDeleted)
	fmt.Printf("AND: %t, OR: %t, NOT: %t\n", isActive && isDeleted, isActive || isDeleted, !isActive)

	// ===================
	// String Type
	// ===================
	fmt.Println("\n=== String Type ===")

	var str string = "Hello, Go!"
	rawStr := `This is a raw string
	with multiple lines
	and no escape processing \n`

	fmt.Printf("String: %s, Length: %d\n", str, len(str))
	fmt.Printf("Raw string:\n%s\n", rawStr)

	// String operations
	fmt.Printf("Concatenation: %s\n", str + " Welcome!")
	fmt.Printf("Substring [0:5]: %s\n", str[0:5])
	fmt.Printf("First byte: %d (%c)\n", str[0], str[0])

	// ===================
	// Rune Type (Unicode code point)
	// ===================
	fmt.Println("\n=== Rune Type ===")

	var r rune = 'A'        // Single quotes for runes
	emoji := '🚀'
	chinese := '中'

	fmt.Printf("Rune 'A': %d, %c, %U\n", r, r, r)
	fmt.Printf("Emoji: %c, Unicode: %U\n", emoji, emoji)
	fmt.Printf("Chinese: %c, Unicode: %U\n", chinese, chinese)

	// Iterate over string as runes
	text := "Go语言"
	fmt.Print("Runes in 'Go语言': ")
	for _, r := range text {
		fmt.Printf("%c ", r)
	}
	fmt.Println()

	// ===================
	// Byte Type (alias for uint8)
	// ===================
	fmt.Println("\n=== Byte Type ===")

	var b byte = 65 // ASCII 'A'
	bytes := []byte("Hello")

	fmt.Printf("Byte: %d (%c)\n", b, b)
	fmt.Printf("Bytes: %v\n", bytes)
	fmt.Printf("Bytes as string: %s\n", string(bytes))

	// ===================
	// Type Aliases
	// ===================
	fmt.Println("\n=== Type Aliases ===")

	type UserID int
	type Temperature float64

	var userID UserID = 12345
	var temp Temperature = 98.6

	fmt.Printf("UserID: %d (type: %T)\n", userID, userID)
	fmt.Printf("Temperature: %.1f (type: %T)\n", temp, temp)

	// ===================
	// Type Conversion
	// ===================
	fmt.Println("\n=== Type Conversion ===")

	// Numeric conversions (explicit only!)
	intVal := 42
	floatVal := float64(intVal)
	backToInt := int(floatVal)

	fmt.Printf("int to float64: %d -> %f\n", intVal, floatVal)
	fmt.Printf("float64 to int: %f -> %d\n", floatVal, backToInt)

	// String conversions
	numStr := strconv.Itoa(123)           // int to string
	parsedInt, _ := strconv.Atoi("456")   // string to int
	parsedFloat, _ := strconv.ParseFloat("3.14", 64)

	fmt.Printf("Itoa(123): %s\n", numStr)
	fmt.Printf("Atoi(\"456\"): %d\n", parsedInt)
	fmt.Printf("ParseFloat(\"3.14\"): %f\n", parsedFloat)

	// ===================
	// Type Inspection
	// ===================
	fmt.Println("\n=== Type Inspection ===")

	var anyValue interface{} = 42
	fmt.Printf("Value: %v, Type: %T\n", anyValue, anyValue)
	fmt.Printf("Reflect type: %s\n", reflect.TypeOf(anyValue))

	// Size of types
	fmt.Println("\n=== Type Sizes ===")
	fmt.Printf("int: %d bytes\n", unsafe.Sizeof(i))
	fmt.Printf("int64: %d bytes\n", unsafe.Sizeof(i64))
	fmt.Printf("float64: %d bytes\n", unsafe.Sizeof(f64))
	fmt.Printf("string: %d bytes (header only)\n", unsafe.Sizeof(str))
}

// Add returns the sum of two integers
func Add(a, b int) int {
	return a + b
}

// IsEven checks if a number is even
func IsEven(n int) bool {
	return n%2 == 0
}

// ParseInt safely parses a string to int
func ParseInt(s string) (int, error) {
	return strconv.Atoi(s)
}

// RuneCount returns the number of runes in a string
func RuneCount(s string) int {
	return len([]rune(s))
}
