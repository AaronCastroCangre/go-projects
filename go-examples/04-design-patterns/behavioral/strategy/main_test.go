package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestCreditCardPayment(t *testing.T) {
	payment := NewCreditCardPayment("4111111111111234", "123")

	result := payment.Pay(100.00)

	if !strings.Contains(result, "1234") {
		t.Error("result should contain last 4 digits")
	}

	if !strings.Contains(result, "100.00") {
		t.Error("result should contain amount")
	}
}

func TestPayPalPayment(t *testing.T) {
	payment := NewPayPalPayment("user@example.com")

	result := payment.Pay(50.00)

	if !strings.Contains(result, "user@example.com") {
		t.Error("result should contain email")
	}

	if payment.GetName() != "PayPal" {
		t.Errorf("GetName() = %q; want PayPal", payment.GetName())
	}
}

func TestCryptoPayment(t *testing.T) {
	payment := NewCryptoPayment("0x1234567890abcdef", "ETH")

	result := payment.Pay(200.00)

	if !strings.Contains(result, "ETH") {
		t.Error("result should contain currency")
	}

	if !strings.Contains(payment.GetName(), "ETH") {
		t.Error("GetName should contain currency")
	}
}

func TestShoppingCart(t *testing.T) {
	cart := NewShoppingCart()

	cart.AddItem(Item{Name: "Item1", Price: 10.00})
	cart.AddItem(Item{Name: "Item2", Price: 20.00})

	total := cart.GetTotal()
	if total != 30.00 {
		t.Errorf("GetTotal() = %.2f; want 30.00", total)
	}
}

func TestShoppingCartCheckout(t *testing.T) {
	cart := NewShoppingCart()
	cart.AddItem(Item{Name: "Item", Price: 100.00})

	// No payment method
	result := cart.Checkout()
	if !strings.Contains(result, "No payment method") {
		t.Error("should indicate no payment method")
	}

	// With payment method
	cart.SetPaymentStrategy(NewPayPalPayment("test@test.com"))
	result = cart.Checkout()
	if strings.Contains(result, "No payment method") {
		t.Error("should not indicate no payment method")
	}
}

func TestBubbleSort(t *testing.T) {
	sorter := &BubbleSort{}
	data := []int{5, 2, 8, 1, 9}
	expected := []int{1, 2, 5, 8, 9}

	result := sorter.Sort(data)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Sort() = %v; want %v", result, expected)
	}

	// Original should be unchanged
	if data[0] != 5 {
		t.Error("original data should not be modified")
	}
}

func TestQuickSort(t *testing.T) {
	sorter := &QuickSort{}
	data := []int{5, 2, 8, 1, 9}
	expected := []int{1, 2, 5, 8, 9}

	result := sorter.Sort(data)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Sort() = %v; want %v", result, expected)
	}
}

func TestMergeSort(t *testing.T) {
	sorter := &MergeSort{}
	data := []int{5, 2, 8, 1, 9}
	expected := []int{1, 2, 5, 8, 9}

	result := sorter.Sort(data)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Sort() = %v; want %v", result, expected)
	}
}

func TestSorterSetStrategy(t *testing.T) {
	sorter := NewSorter(&BubbleSort{})
	data := []int{3, 1, 2}

	result1 := sorter.Sort(data)

	sorter.SetStrategy(&QuickSort{})
	result2 := sorter.Sort(data)

	if !reflect.DeepEqual(result1, result2) {
		t.Error("both strategies should produce same result")
	}
}

func TestUpperCaseFormatter(t *testing.T) {
	formatter := &UpperCaseFormatter{}
	result := formatter.Format("hello world")

	if result != "HELLO WORLD" {
		t.Errorf("Format() = %q; want 'HELLO WORLD'", result)
	}
}

func TestLowerCaseFormatter(t *testing.T) {
	formatter := &LowerCaseFormatter{}
	result := formatter.Format("HELLO WORLD")

	if result != "hello world" {
		t.Errorf("Format() = %q; want 'hello world'", result)
	}
}

func TestTitleCaseFormatter(t *testing.T) {
	formatter := &TitleCaseFormatter{}
	result := formatter.Format("hello world")

	if result != "Hello World" {
		t.Errorf("Format() = %q; want 'Hello World'", result)
	}
}

func TestTextEditor(t *testing.T) {
	editor := NewTextEditor(&UpperCaseFormatter{})

	result := editor.FormatText("test")
	if result != "TEST" {
		t.Errorf("FormatText() = %q; want 'TEST'", result)
	}

	editor.SetFormatter(&LowerCaseFormatter{})
	result = editor.FormatText("TEST")
	if result != "test" {
		t.Errorf("FormatText() = %q; want 'test'", result)
	}
}

func TestTextEditorNoFormatter(t *testing.T) {
	editor := &TextEditor{}

	result := editor.FormatText("test")
	if result != "test" {
		t.Errorf("FormatText() without formatter = %q; want 'test'", result)
	}
}

func TestZipCompression(t *testing.T) {
	compression := &ZipCompression{}

	result := compression.Compress([]string{"file1.txt", "file2.txt"})
	if !strings.Contains(result, "2 files") {
		t.Error("result should contain file count")
	}

	if compression.GetExtension() != ".zip" {
		t.Errorf("GetExtension() = %q; want '.zip'", compression.GetExtension())
	}
}

func TestTarGzCompression(t *testing.T) {
	compression := &TarGzCompression{}

	if compression.GetExtension() != ".tar.gz" {
		t.Errorf("GetExtension() = %q; want '.tar.gz'", compression.GetExtension())
	}
}

func TestRarCompression(t *testing.T) {
	compression := &RarCompression{}

	if compression.GetExtension() != ".rar" {
		t.Errorf("GetExtension() = %q; want '.rar'", compression.GetExtension())
	}
}

func TestFileCompressor(t *testing.T) {
	compressor := NewFileCompressor(&ZipCompression{})
	files := []string{"a.txt", "b.txt", "c.txt"}

	result := compressor.CompressFiles(files)
	if !strings.Contains(result, "3 files") {
		t.Error("result should contain correct file count")
	}

	compressor.SetStrategy(&TarGzCompression{})
	result = compressor.CompressFiles(files)
	if !strings.Contains(result, "tar.gz") {
		t.Error("result should mention tar.gz")
	}
}

// Benchmark

func BenchmarkBubbleSort(b *testing.B) {
	data := []int{64, 34, 25, 12, 22, 11, 90, 55, 33, 77}
	sorter := &BubbleSort{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter.Sort(data)
	}
}

func BenchmarkQuickSort(b *testing.B) {
	data := []int{64, 34, 25, 12, 22, 11, 90, 55, 33, 77}
	sorter := &QuickSort{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter.Sort(data)
	}
}

func BenchmarkMergeSort(b *testing.B) {
	data := []int{64, 34, 25, 12, 22, 11, 90, 55, 33, 77}
	sorter := &MergeSort{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sorter.Sort(data)
	}
}
