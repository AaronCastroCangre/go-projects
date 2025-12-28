package main

import (
	"strings"
	"testing"
)

func TestWindowsFactory(t *testing.T) {
	factory := &WindowsFactory{}

	button := factory.CreateButton()
	checkbox := factory.CreateCheckbox()
	textField := factory.CreateTextField()

	if button == nil {
		t.Error("CreateButton should return non-nil")
	}

	if checkbox == nil {
		t.Error("CreateCheckbox should return non-nil")
	}

	if textField == nil {
		t.Error("CreateTextField should return non-nil")
	}
}

func TestMacOSFactory(t *testing.T) {
	factory := &MacOSFactory{}

	button := factory.CreateButton()
	if !strings.Contains(button.Render(), "macOS") {
		t.Error("macOS button should render with macOS style")
	}
}

func TestLinuxFactory(t *testing.T) {
	factory := &LinuxFactory{}

	button := factory.CreateButton()
	if !strings.Contains(button.Render(), "Linux") {
		t.Error("Linux button should render with Linux style")
	}
}

func TestGetGUIFactory(t *testing.T) {
	tests := []struct {
		os string
	}{
		{"windows"},
		{"macos"},
		{"linux"},
		{"unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.os, func(t *testing.T) {
			factory := GetGUIFactory(tt.os)
			if factory == nil {
				t.Error("factory should not be nil")
			}

			// Verify factory creates components
			button := factory.CreateButton()
			if button == nil {
				t.Error("CreateButton should return non-nil")
			}
		})
	}
}

func TestWindowsButton(t *testing.T) {
	button := &WindowsButton{}

	render := button.Render()
	if !strings.Contains(render, "Windows") {
		t.Error("Windows button should contain Windows in render")
	}

	click := button.OnClick()
	if click == "" {
		t.Error("OnClick should return non-empty string")
	}
}

func TestWindowsCheckbox(t *testing.T) {
	checkbox := &WindowsCheckbox{}

	// Initially unchecked
	if strings.Contains(checkbox.Render(), "X") {
		t.Error("Checkbox should be unchecked initially")
	}

	// Toggle
	checkbox.Check()

	if !strings.Contains(checkbox.Render(), "X") {
		t.Error("Checkbox should be checked after toggle")
	}
}

func TestWindowsTextField(t *testing.T) {
	textField := &WindowsTextField{}

	textField.SetValue("Hello")

	if !strings.Contains(textField.Render(), "Hello") {
		t.Error("TextField should contain the set value")
	}
}

func TestMacOSCheckbox(t *testing.T) {
	checkbox := &MacOSCheckbox{}

	// Toggle twice
	checkbox.Check()
	checkbox.Check()

	// Should be back to unchecked
	if strings.Contains(checkbox.Render(), "✓") {
		t.Error("Checkbox should be unchecked after two toggles")
	}
}

func TestApplication(t *testing.T) {
	factory := &WindowsFactory{}
	app := NewApplication(factory)

	if app == nil {
		t.Fatal("NewApplication should return non-nil")
	}

	render := app.Render()
	if render == "" {
		t.Error("Render should return non-empty string")
	}
}

func TestApplicationRenderContainsAllComponents(t *testing.T) {
	factory := &WindowsFactory{}
	app := NewApplication(factory)

	render := app.Render()

	// Should contain button, checkbox, and text field
	if !strings.Contains(render, "Button") {
		t.Error("Render should contain button")
	}

	if !strings.Contains(render, "Checkbox") {
		t.Error("Render should contain checkbox")
	}

	if !strings.Contains(render, "TextField") {
		t.Error("Render should contain text field")
	}
}

// Benchmark

func BenchmarkGetGUIFactory(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GetGUIFactory("windows")
	}
}

func BenchmarkNewApplication(b *testing.B) {
	factory := &WindowsFactory{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		NewApplication(factory)
	}
}
