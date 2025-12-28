// Package main demonstrates the Strategy pattern
// Strategy defines a family of interchangeable algorithms
package main

import (
	"fmt"
	"sort"
	"strings"
)

// ===================
// Strategy Interface
// ===================

// PaymentStrategy defines the payment algorithm
type PaymentStrategy interface {
	Pay(amount float64) string
	GetName() string
}

// ===================
// Concrete Strategies
// ===================

// CreditCardPayment pays with credit card
type CreditCardPayment struct {
	cardNumber string
	cvv        string
}

func NewCreditCardPayment(cardNumber, cvv string) *CreditCardPayment {
	return &CreditCardPayment{cardNumber: cardNumber, cvv: cvv}
}

func (c *CreditCardPayment) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f with Credit Card ending in %s", amount, c.cardNumber[len(c.cardNumber)-4:])
}

func (c *CreditCardPayment) GetName() string { return "Credit Card" }

// PayPalPayment pays with PayPal
type PayPalPayment struct {
	email string
}

func NewPayPalPayment(email string) *PayPalPayment {
	return &PayPalPayment{email: email}
}

func (p *PayPalPayment) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f with PayPal account %s", amount, p.email)
}

func (p *PayPalPayment) GetName() string { return "PayPal" }

// CryptoPayment pays with cryptocurrency
type CryptoPayment struct {
	walletAddress string
	currency      string
}

func NewCryptoPayment(wallet, currency string) *CryptoPayment {
	return &CryptoPayment{walletAddress: wallet, currency: currency}
}

func (c *CryptoPayment) Pay(amount float64) string {
	return fmt.Sprintf("Paid $%.2f in %s to wallet %s...", amount, c.currency, c.walletAddress[:8])
}

func (c *CryptoPayment) GetName() string { return "Crypto " + c.currency }

// ===================
// Context
// ===================

// ShoppingCart uses a payment strategy
type ShoppingCart struct {
	items           []Item
	paymentStrategy PaymentStrategy
}

// Item represents a cart item
type Item struct {
	Name  string
	Price float64
}

// NewShoppingCart creates a new shopping cart
func NewShoppingCart() *ShoppingCart {
	return &ShoppingCart{items: []Item{}}
}

// AddItem adds an item to the cart
func (s *ShoppingCart) AddItem(item Item) {
	s.items = append(s.items, item)
}

// SetPaymentStrategy sets the payment strategy
func (s *ShoppingCart) SetPaymentStrategy(strategy PaymentStrategy) {
	s.paymentStrategy = strategy
}

// GetTotal returns the total price
func (s *ShoppingCart) GetTotal() float64 {
	total := 0.0
	for _, item := range s.items {
		total += item.Price
	}
	return total
}

// Checkout processes the payment
func (s *ShoppingCart) Checkout() string {
	if s.paymentStrategy == nil {
		return "No payment method selected"
	}
	return s.paymentStrategy.Pay(s.GetTotal())
}

// ===================
// Sorting Strategy Example
// ===================

// SortStrategy defines a sorting algorithm
type SortStrategy interface {
	Sort(data []int) []int
	GetName() string
}

// BubbleSort implements bubble sort
type BubbleSort struct{}

func (b *BubbleSort) Sort(data []int) []int {
	result := make([]int, len(data))
	copy(result, data)

	n := len(result)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if result[j] > result[j+1] {
				result[j], result[j+1] = result[j+1], result[j]
			}
		}
	}
	return result
}

func (b *BubbleSort) GetName() string { return "Bubble Sort" }

// QuickSort implements quick sort
type QuickSort struct{}

func (q *QuickSort) Sort(data []int) []int {
	result := make([]int, len(data))
	copy(result, data)
	sort.Ints(result) // Using Go's optimized sort
	return result
}

func (q *QuickSort) GetName() string { return "Quick Sort" }

// MergeSort implements merge sort
type MergeSort struct{}

func (m *MergeSort) Sort(data []int) []int {
	result := make([]int, len(data))
	copy(result, data)
	return m.mergeSort(result)
}

func (m *MergeSort) mergeSort(data []int) []int {
	if len(data) <= 1 {
		return data
	}

	mid := len(data) / 2
	left := m.mergeSort(data[:mid])
	right := m.mergeSort(data[mid:])

	return m.merge(left, right)
}

func (m *MergeSort) merge(left, right []int) []int {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] < right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}

	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result
}

func (m *MergeSort) GetName() string { return "Merge Sort" }

// Sorter uses a sort strategy
type Sorter struct {
	strategy SortStrategy
}

func NewSorter(strategy SortStrategy) *Sorter {
	return &Sorter{strategy: strategy}
}

func (s *Sorter) SetStrategy(strategy SortStrategy) {
	s.strategy = strategy
}

func (s *Sorter) Sort(data []int) []int {
	return s.strategy.Sort(data)
}

// ===================
// Text Formatter Strategy
// ===================

// TextFormatter formats text
type TextFormatter interface {
	Format(text string) string
}

// UpperCaseFormatter converts to uppercase
type UpperCaseFormatter struct{}

func (u *UpperCaseFormatter) Format(text string) string {
	return strings.ToUpper(text)
}

// LowerCaseFormatter converts to lowercase
type LowerCaseFormatter struct{}

func (l *LowerCaseFormatter) Format(text string) string {
	return strings.ToLower(text)
}

// TitleCaseFormatter converts to title case
type TitleCaseFormatter struct{}

func (t *TitleCaseFormatter) Format(text string) string {
	return strings.Title(strings.ToLower(text))
}

// TextEditor uses a text formatter
type TextEditor struct {
	formatter TextFormatter
}

func NewTextEditor(formatter TextFormatter) *TextEditor {
	return &TextEditor{formatter: formatter}
}

func (e *TextEditor) SetFormatter(formatter TextFormatter) {
	e.formatter = formatter
}

func (e *TextEditor) FormatText(text string) string {
	if e.formatter == nil {
		return text
	}
	return e.formatter.Format(text)
}

// ===================
// Compression Strategy
// ===================

// CompressionStrategy compresses files
type CompressionStrategy interface {
	Compress(files []string) string
	GetExtension() string
}

// ZipCompression uses ZIP format
type ZipCompression struct{}

func (z *ZipCompression) Compress(files []string) string {
	return fmt.Sprintf("Creating archive.zip with %d files", len(files))
}

func (z *ZipCompression) GetExtension() string { return ".zip" }

// TarGzCompression uses tar.gz format
type TarGzCompression struct{}

func (t *TarGzCompression) Compress(files []string) string {
	return fmt.Sprintf("Creating archive.tar.gz with %d files", len(files))
}

func (t *TarGzCompression) GetExtension() string { return ".tar.gz" }

// RarCompression uses RAR format
type RarCompression struct{}

func (r *RarCompression) Compress(files []string) string {
	return fmt.Sprintf("Creating archive.rar with %d files", len(files))
}

func (r *RarCompression) GetExtension() string { return ".rar" }

// FileCompressor uses compression strategy
type FileCompressor struct {
	strategy CompressionStrategy
}

func NewFileCompressor(strategy CompressionStrategy) *FileCompressor {
	return &FileCompressor{strategy: strategy}
}

func (f *FileCompressor) SetStrategy(strategy CompressionStrategy) {
	f.strategy = strategy
}

func (f *FileCompressor) CompressFiles(files []string) string {
	return f.strategy.Compress(files)
}

func main() {
	fmt.Println("=== Strategy Pattern ===")
	fmt.Println("Family of interchangeable algorithms")
	fmt.Println()

	// ===================
	// Payment Strategy
	// ===================
	fmt.Println("=== Payment Strategy ===")

	cart := NewShoppingCart()
	cart.AddItem(Item{Name: "Laptop", Price: 999.99})
	cart.AddItem(Item{Name: "Mouse", Price: 29.99})
	cart.AddItem(Item{Name: "Keyboard", Price: 79.99})

	fmt.Printf("Total: $%.2f\n", cart.GetTotal())

	// Pay with credit card
	cart.SetPaymentStrategy(NewCreditCardPayment("4111111111111234", "123"))
	fmt.Println(cart.Checkout())

	// Switch to PayPal
	cart.SetPaymentStrategy(NewPayPalPayment("user@example.com"))
	fmt.Println(cart.Checkout())

	// Switch to Crypto
	cart.SetPaymentStrategy(NewCryptoPayment("0x1234567890abcdef", "ETH"))
	fmt.Println(cart.Checkout())

	// ===================
	// Sorting Strategy
	// ===================
	fmt.Println("\n=== Sorting Strategy ===")

	data := []int{64, 34, 25, 12, 22, 11, 90}
	fmt.Printf("Original: %v\n", data)

	sorter := NewSorter(&BubbleSort{})
	fmt.Printf("Bubble Sort: %v\n", sorter.Sort(data))

	sorter.SetStrategy(&QuickSort{})
	fmt.Printf("Quick Sort: %v\n", sorter.Sort(data))

	sorter.SetStrategy(&MergeSort{})
	fmt.Printf("Merge Sort: %v\n", sorter.Sort(data))

	// ===================
	// Text Formatter Strategy
	// ===================
	fmt.Println("\n=== Text Formatter Strategy ===")

	editor := NewTextEditor(&UpperCaseFormatter{})
	text := "Hello World from Go"

	fmt.Printf("Original: %s\n", text)
	fmt.Printf("Upper: %s\n", editor.FormatText(text))

	editor.SetFormatter(&LowerCaseFormatter{})
	fmt.Printf("Lower: %s\n", editor.FormatText(text))

	editor.SetFormatter(&TitleCaseFormatter{})
	fmt.Printf("Title: %s\n", editor.FormatText(text))

	// ===================
	// Compression Strategy
	// ===================
	fmt.Println("\n=== Compression Strategy ===")

	files := []string{"doc1.txt", "doc2.txt", "image.png"}

	compressor := NewFileCompressor(&ZipCompression{})
	fmt.Println(compressor.CompressFiles(files))

	compressor.SetStrategy(&TarGzCompression{})
	fmt.Println(compressor.CompressFiles(files))

	compressor.SetStrategy(&RarCompression{})
	fmt.Println(compressor.CompressFiles(files))
}
