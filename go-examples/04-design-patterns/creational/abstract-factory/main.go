// Package main demonstrates the Abstract Factory pattern
// Abstract Factory creates families of related objects
package main

import "fmt"

// ===================
// Abstract Products
// ===================

// Button is an abstract product
type Button interface {
	Render() string
	OnClick() string
}

// Checkbox is an abstract product
type Checkbox interface {
	Render() string
	Check() string
}

// TextField is an abstract product
type TextField interface {
	Render() string
	SetValue(value string) string
}

// ===================
// Concrete Products - Windows
// ===================

type WindowsButton struct{}

func (b *WindowsButton) Render() string  { return "[Windows Button]" }
func (b *WindowsButton) OnClick() string { return "Windows button clicked" }

type WindowsCheckbox struct{ checked bool }

func (c *WindowsCheckbox) Render() string {
	if c.checked {
		return "[X] Windows Checkbox"
	}
	return "[ ] Windows Checkbox"
}
func (c *WindowsCheckbox) Check() string {
	c.checked = !c.checked
	return "Windows checkbox toggled"
}

type WindowsTextField struct{ value string }

func (t *WindowsTextField) Render() string { return fmt.Sprintf("[Windows TextField: %s]", t.value) }
func (t *WindowsTextField) SetValue(value string) string {
	t.value = value
	return "Windows text updated"
}

// ===================
// Concrete Products - macOS
// ===================

type MacOSButton struct{}

func (b *MacOSButton) Render() string  { return "(macOS Button)" }
func (b *MacOSButton) OnClick() string { return "macOS button clicked" }

type MacOSCheckbox struct{ checked bool }

func (c *MacOSCheckbox) Render() string {
	if c.checked {
		return "(✓) macOS Checkbox"
	}
	return "( ) macOS Checkbox"
}
func (c *MacOSCheckbox) Check() string {
	c.checked = !c.checked
	return "macOS checkbox toggled"
}

type MacOSTextField struct{ value string }

func (t *MacOSTextField) Render() string { return fmt.Sprintf("(macOS TextField: %s)", t.value) }
func (t *MacOSTextField) SetValue(value string) string {
	t.value = value
	return "macOS text updated"
}

// ===================
// Concrete Products - Linux
// ===================

type LinuxButton struct{}

func (b *LinuxButton) Render() string  { return "<Linux Button>" }
func (b *LinuxButton) OnClick() string { return "Linux button clicked" }

type LinuxCheckbox struct{ checked bool }

func (c *LinuxCheckbox) Render() string {
	if c.checked {
		return "<*> Linux Checkbox"
	}
	return "< > Linux Checkbox"
}
func (c *LinuxCheckbox) Check() string {
	c.checked = !c.checked
	return "Linux checkbox toggled"
}

type LinuxTextField struct{ value string }

func (t *LinuxTextField) Render() string { return fmt.Sprintf("<Linux TextField: %s>", t.value) }
func (t *LinuxTextField) SetValue(value string) string {
	t.value = value
	return "Linux text updated"
}

// ===================
// Abstract Factory
// ===================

// GUIFactory is the abstract factory interface
type GUIFactory interface {
	CreateButton() Button
	CreateCheckbox() Checkbox
	CreateTextField() TextField
}

// ===================
// Concrete Factories
// ===================

type WindowsFactory struct{}

func (f *WindowsFactory) CreateButton() Button       { return &WindowsButton{} }
func (f *WindowsFactory) CreateCheckbox() Checkbox   { return &WindowsCheckbox{} }
func (f *WindowsFactory) CreateTextField() TextField { return &WindowsTextField{} }

type MacOSFactory struct{}

func (f *MacOSFactory) CreateButton() Button       { return &MacOSButton{} }
func (f *MacOSFactory) CreateCheckbox() Checkbox   { return &MacOSCheckbox{} }
func (f *MacOSFactory) CreateTextField() TextField { return &MacOSTextField{} }

type LinuxFactory struct{}

func (f *LinuxFactory) CreateButton() Button       { return &LinuxButton{} }
func (f *LinuxFactory) CreateCheckbox() Checkbox   { return &LinuxCheckbox{} }
func (f *LinuxFactory) CreateTextField() TextField { return &LinuxTextField{} }

// ===================
// Factory Provider
// ===================

// GetGUIFactory returns the appropriate factory for the OS
func GetGUIFactory(os string) GUIFactory {
	switch os {
	case "windows":
		return &WindowsFactory{}
	case "macos":
		return &MacOSFactory{}
	case "linux":
		return &LinuxFactory{}
	default:
		return &LinuxFactory{}
	}
}

// ===================
// Application using Abstract Factory
// ===================

// Application represents a GUI application
type Application struct {
	factory  GUIFactory
	button   Button
	checkbox Checkbox
	textField TextField
}

// NewApplication creates an application with the given factory
func NewApplication(factory GUIFactory) *Application {
	return &Application{
		factory:   factory,
		button:    factory.CreateButton(),
		checkbox:  factory.CreateCheckbox(),
		textField: factory.CreateTextField(),
	}
}

// Render renders all UI components
func (a *Application) Render() string {
	return fmt.Sprintf("%s %s %s",
		a.button.Render(),
		a.checkbox.Render(),
		a.textField.Render())
}

func main() {
	fmt.Println("=== Abstract Factory Pattern ===")
	fmt.Println("Creates families of related objects")
	fmt.Println()

	// ===================
	// Using Different Factories
	// ===================
	operatingSystems := []string{"windows", "macos", "linux"}

	for _, os := range operatingSystems {
		fmt.Printf("=== %s ===\n", os)

		factory := GetGUIFactory(os)
		app := NewApplication(factory)

		fmt.Println("UI:", app.Render())

		// Interact with components
		fmt.Println(app.button.OnClick())
		fmt.Println(app.checkbox.Check())
		fmt.Println(app.textField.SetValue("Hello"))

		fmt.Println()
	}

	// ===================
	// Direct Factory Usage
	// ===================
	fmt.Println("=== Direct Factory Usage ===")

	winFactory := &WindowsFactory{}
	winButton := winFactory.CreateButton()
	winCheckbox := winFactory.CreateCheckbox()

	fmt.Println(winButton.Render())
	fmt.Println(winButton.OnClick())
	fmt.Println(winCheckbox.Render())
	fmt.Println(winCheckbox.Check())
	fmt.Println(winCheckbox.Render())
}
