package main

import (
	"testing"
	"unsafe"
)

func TestStringToBytes(t *testing.T) {
	original := "Hello, World!"
	bytes := StringToBytes(original)

	if string(bytes) != original {
		t.Errorf("StringToBytes conversion failed")
	}

	if len(bytes) != len(original) {
		t.Errorf("length mismatch: got %d, want %d", len(bytes), len(original))
	}
}

func TestStringToBytesEmpty(t *testing.T) {
	bytes := StringToBytes("")

	if bytes != nil {
		t.Errorf("empty string should return nil slice")
	}
}

func TestBytesToString(t *testing.T) {
	original := []byte("Hello, World!")
	str := BytesToString(original)

	if str != string(original) {
		t.Errorf("BytesToString conversion failed")
	}
}

func TestBytesToStringEmpty(t *testing.T) {
	str := BytesToString([]byte{})

	if str != "" {
		t.Errorf("empty bytes should return empty string")
	}
}

func TestIntToFloat(t *testing.T) {
	// 3.14 represented as int64 bits
	bits := int64(4614253070214989087)
	f := IntToFloat(bits)

	if f < 3.13 || f > 3.15 {
		t.Errorf("IntToFloat(%d) = %f; want ~3.14", bits, f)
	}
}

func TestFloatToInt(t *testing.T) {
	f := 3.14
	i := FloatToInt(f)

	// Convert back and compare
	f2 := IntToFloat(i)
	if f != f2 {
		t.Errorf("round-trip failed: %f -> %d -> %f", f, i, f2)
	}
}

func TestSizeof(t *testing.T) {
	tests := []struct {
		name     string
		size     uintptr
		expected uintptr
	}{
		{"int8", unsafe.Sizeof(int8(0)), 1},
		{"int16", unsafe.Sizeof(int16(0)), 2},
		{"int32", unsafe.Sizeof(int32(0)), 4},
		{"int64", unsafe.Sizeof(int64(0)), 8},
		{"float32", unsafe.Sizeof(float32(0)), 4},
		{"float64", unsafe.Sizeof(float64(0)), 8},
		{"bool", unsafe.Sizeof(true), 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.size != tt.expected {
				t.Errorf("Sizeof(%s) = %d; want %d", tt.name, tt.size, tt.expected)
			}
		})
	}
}

func TestStructPadding(t *testing.T) {
	type Padded struct {
		a int8
		b int64
		c int8
	}

	type Compact struct {
		b int64
		a int8
		c int8
	}

	paddedSize := unsafe.Sizeof(Padded{})
	compactSize := unsafe.Sizeof(Compact{})

	// Padded should be larger due to alignment padding
	if paddedSize <= compactSize {
		t.Errorf("Padded(%d) should be larger than Compact(%d)", paddedSize, compactSize)
	}
}

func TestFieldOffset(t *testing.T) {
	type Example struct {
		a int32
		b int64
		c int16
	}

	// First field should be at offset 0
	if unsafe.Offsetof(Example{}.a) != 0 {
		t.Error("first field should have offset 0")
	}

	// b should be after a with alignment padding
	offsetB := unsafe.Offsetof(Example{}.b)
	if offsetB < 4 {
		t.Errorf("b offset = %d; should be >= 4", offsetB)
	}

	// c should be after b
	offsetC := unsafe.Offsetof(Example{}.c)
	if offsetC <= offsetB {
		t.Errorf("c offset = %d; should be > b offset %d", offsetC, offsetB)
	}
}

func TestSliceHeader(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}
	header := (*SliceHeader)(unsafe.Pointer(&slice))

	if header.Len != 5 {
		t.Errorf("Len = %d; want 5", header.Len)
	}

	if header.Cap < 5 {
		t.Errorf("Cap = %d; want >= 5", header.Cap)
	}

	if header.Data == 0 {
		t.Error("Data should not be nil")
	}
}

func TestStringHeader(t *testing.T) {
	str := "Hello"
	header := (*StringHeader)(unsafe.Pointer(&str))

	if header.Len != 5 {
		t.Errorf("Len = %d; want 5", header.Len)
	}

	if header.Data == 0 {
		t.Error("Data should not be nil")
	}
}

func TestPointerArithmetic(t *testing.T) {
	arr := [5]int{10, 20, 30, 40, 50}
	ptr0 := &arr[0]

	for i := 0; i < 5; i++ {
		ptr := (*int)(unsafe.Pointer(uintptr(unsafe.Pointer(ptr0)) + uintptr(i)*unsafe.Sizeof(arr[0])))
		if *ptr != arr[i] {
			t.Errorf("arr[%d] via pointer = %d; want %d", i, *ptr, arr[i])
		}
	}
}

func TestAlignment(t *testing.T) {
	// All types should have alignment that divides their size
	tests := []struct {
		name  string
		size  uintptr
		align uintptr
	}{
		{"int8", unsafe.Sizeof(int8(0)), unsafe.Alignof(int8(0))},
		{"int16", unsafe.Sizeof(int16(0)), unsafe.Alignof(int16(0))},
		{"int32", unsafe.Sizeof(int32(0)), unsafe.Alignof(int32(0))},
		{"int64", unsafe.Sizeof(int64(0)), unsafe.Alignof(int64(0))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.size%tt.align != 0 {
				t.Errorf("size %d not aligned to %d", tt.size, tt.align)
			}
		})
	}
}

func TestGenericSizeof(t *testing.T) {
	if Sizeof[int32]() != 4 {
		t.Errorf("Sizeof[int32]() = %d; want 4", Sizeof[int32]())
	}

	if Sizeof[int64]() != 8 {
		t.Errorf("Sizeof[int64]() = %d; want 8", Sizeof[int64]())
	}
}

func TestGenericAlignof(t *testing.T) {
	if Alignof[int32]() != 4 {
		t.Errorf("Alignof[int32]() = %d; want 4", Alignof[int32]())
	}

	if Alignof[int64]() != 8 {
		t.Errorf("Alignof[int64]() = %d; want 8", Alignof[int64]())
	}
}

// Benchmarks

func BenchmarkStringToBytes(b *testing.B) {
	s := "Hello, World! This is a test string."

	b.Run("unsafe", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = StringToBytes(s)
		}
	})

	b.Run("copy", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = []byte(s)
		}
	})
}

func BenchmarkBytesToString(b *testing.B) {
	bytes := []byte("Hello, World! This is a test string.")

	b.Run("unsafe", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = BytesToString(bytes)
		}
	})

	b.Run("copy", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = string(bytes)
		}
	})
}
