package main

import (
	"strings"
	"testing"
)

func TestTextEditor(t *testing.T) {
	editor := NewTextEditor()

	editor.Write("Hello")
	if editor.GetContent() != "Hello" {
		t.Errorf("GetContent() = %q; want 'Hello'", editor.GetContent())
	}

	editor.Write(" World")
	if editor.GetContent() != "Hello World" {
		t.Errorf("GetContent() = %q; want 'Hello World'", editor.GetContent())
	}
}

func TestTextEditorDelete(t *testing.T) {
	editor := NewTextEditor()
	editor.Write("Hello World")

	deleted := editor.Delete(5)
	if deleted != "World" {
		t.Errorf("Delete returned %q; want 'World'", deleted)
	}

	if editor.GetContent() != "Hello " {
		t.Errorf("GetContent() = %q; want 'Hello '", editor.GetContent())
	}
}

func TestTextEditorCopy(t *testing.T) {
	editor := NewTextEditor()
	editor.Write("Hello World")

	copied := editor.Copy(0, 5)
	if copied != "Hello" {
		t.Errorf("Copy returned %q; want 'Hello'", copied)
	}

	if editor.GetClipboard() != "Hello" {
		t.Errorf("GetClipboard() = %q; want 'Hello'", editor.GetClipboard())
	}
}

func TestWriteCommand(t *testing.T) {
	editor := NewTextEditor()
	cmd := NewWriteCommand(editor, "Test")

	result := cmd.Execute()
	if !strings.Contains(result, "Test") {
		t.Error("Execute should mention written text")
	}

	if editor.GetContent() != "Test" {
		t.Errorf("Content = %q; want 'Test'", editor.GetContent())
	}
}

func TestWriteCommandUndo(t *testing.T) {
	editor := NewTextEditor()
	cmd := NewWriteCommand(editor, "Test")

	cmd.Execute()
	cmd.Undo()

	if editor.GetContent() != "" {
		t.Errorf("After undo, content = %q; want empty", editor.GetContent())
	}
}

func TestDeleteCommand(t *testing.T) {
	editor := NewTextEditor()
	editor.Write("Hello World")

	cmd := NewDeleteCommand(editor, 5)
	result := cmd.Execute()

	if !strings.Contains(result, "World") {
		t.Error("Execute should mention deleted text")
	}

	if editor.GetContent() != "Hello " {
		t.Errorf("Content = %q; want 'Hello '", editor.GetContent())
	}
}

func TestDeleteCommandUndo(t *testing.T) {
	editor := NewTextEditor()
	editor.Write("Hello World")

	cmd := NewDeleteCommand(editor, 5)
	cmd.Execute()
	cmd.Undo()

	if editor.GetContent() != "Hello World" {
		t.Errorf("After undo, content = %q; want 'Hello World'", editor.GetContent())
	}
}

func TestCopyCommand(t *testing.T) {
	editor := NewTextEditor()
	editor.Write("Hello World")

	cmd := NewCopyCommand(editor, 0, 5)
	result := cmd.Execute()

	if !strings.Contains(result, "Hello") {
		t.Error("Execute should mention copied text")
	}

	if editor.GetClipboard() != "Hello" {
		t.Errorf("Clipboard = %q; want 'Hello'", editor.GetClipboard())
	}
}

func TestPasteCommand(t *testing.T) {
	editor := NewTextEditor()
	editor.Write("Hello")
	editor.Copy(0, 5)

	cmd := NewPasteCommand(editor)
	cmd.Execute()

	if editor.GetContent() != "HelloHello" {
		t.Errorf("Content = %q; want 'HelloHello'", editor.GetContent())
	}
}

func TestPasteCommandUndo(t *testing.T) {
	editor := NewTextEditor()
	editor.Write("Hello")
	editor.Copy(0, 5)

	cmd := NewPasteCommand(editor)
	cmd.Execute()
	cmd.Undo()

	if editor.GetContent() != "Hello" {
		t.Errorf("After undo, content = %q; want 'Hello'", editor.GetContent())
	}
}

func TestCommandHistory(t *testing.T) {
	editor := NewTextEditor()
	history := NewCommandHistory()

	history.Execute(NewWriteCommand(editor, "A"))
	history.Execute(NewWriteCommand(editor, "B"))

	if editor.GetContent() != "AB" {
		t.Errorf("Content = %q; want 'AB'", editor.GetContent())
	}

	history.Undo()
	if editor.GetContent() != "A" {
		t.Errorf("After undo, content = %q; want 'A'", editor.GetContent())
	}

	history.Redo()
	if editor.GetContent() != "AB" {
		t.Errorf("After redo, content = %q; want 'AB'", editor.GetContent())
	}
}

func TestCommandHistoryNothingToUndo(t *testing.T) {
	history := NewCommandHistory()

	result := history.Undo()
	if result != "Nothing to undo" {
		t.Errorf("Undo = %q; want 'Nothing to undo'", result)
	}
}

func TestCommandHistoryNothingToRedo(t *testing.T) {
	history := NewCommandHistory()

	result := history.Redo()
	if result != "Nothing to redo" {
		t.Errorf("Redo = %q; want 'Nothing to redo'", result)
	}
}

func TestLight(t *testing.T) {
	light := NewLight("Test")

	if light.IsOn() {
		t.Error("Light should be off initially")
	}

	light.TurnOn()
	if !light.IsOn() {
		t.Error("Light should be on after TurnOn")
	}

	light.TurnOff()
	if light.IsOn() {
		t.Error("Light should be off after TurnOff")
	}
}

func TestLightOnCommand(t *testing.T) {
	light := NewLight("Test")
	cmd := NewLightOnCommand(light)

	result := cmd.Execute()
	if !strings.Contains(result, "ON") {
		t.Error("Execute should mention ON")
	}

	if !light.IsOn() {
		t.Error("Light should be on")
	}
}

func TestLightOnCommandUndo(t *testing.T) {
	light := NewLight("Test")
	cmd := NewLightOnCommand(light)

	cmd.Execute()
	cmd.Undo()

	if light.IsOn() {
		t.Error("Light should be off after undo")
	}
}

func TestRemoteControl(t *testing.T) {
	light := NewLight("Test")
	remote := NewRemoteControl()

	remote.SetCommand(1, NewLightOnCommand(light))
	remote.PressButton(1)

	if !light.IsOn() {
		t.Error("Light should be on after button press")
	}
}

func TestRemoteControlUndo(t *testing.T) {
	light := NewLight("Test")
	remote := NewRemoteControl()

	remote.SetCommand(1, NewLightOnCommand(light))
	remote.PressButton(1)
	remote.PressUndo()

	if light.IsOn() {
		t.Error("Light should be off after undo")
	}
}

func TestRemoteControlNoCommand(t *testing.T) {
	remote := NewRemoteControl()

	result := remote.PressButton(99)
	if result != "No command assigned" {
		t.Errorf("PressButton = %q; want 'No command assigned'", result)
	}
}

func TestMacroCommand(t *testing.T) {
	light1 := NewLight("Light1")
	light2 := NewLight("Light2")

	macro := NewMacroCommand("Party",
		NewLightOnCommand(light1),
		NewLightOnCommand(light2),
	)

	macro.Execute()

	if !light1.IsOn() || !light2.IsOn() {
		t.Error("All lights should be on after macro execute")
	}
}

func TestMacroCommandUndo(t *testing.T) {
	light1 := NewLight("Light1")
	light2 := NewLight("Light2")

	macro := NewMacroCommand("Party",
		NewLightOnCommand(light1),
		NewLightOnCommand(light2),
	)

	macro.Execute()
	macro.Undo()

	if light1.IsOn() || light2.IsOn() {
		t.Error("All lights should be off after macro undo")
	}
}

func TestOrder(t *testing.T) {
	order := NewOrder()

	order.AddItem("Pizza")
	order.AddItem("Salad")

	items := order.GetItems()
	if len(items) != 2 {
		t.Errorf("expected 2 items, got %d", len(items))
	}

	order.RemoveItem("Pizza")
	items = order.GetItems()
	if len(items) != 1 || items[0] != "Salad" {
		t.Error("Pizza should be removed")
	}
}

func TestAddItemCommand(t *testing.T) {
	order := NewOrder()
	cmd := NewAddItemCommand(order, "Burger")

	result := cmd.Execute()
	if !strings.Contains(result, "Burger") {
		t.Error("Execute should mention item")
	}

	if len(order.GetItems()) != 1 {
		t.Error("Order should have 1 item")
	}
}

func TestAddItemCommandUndo(t *testing.T) {
	order := NewOrder()
	cmd := NewAddItemCommand(order, "Burger")

	cmd.Execute()
	cmd.Undo()

	if len(order.GetItems()) != 0 {
		t.Error("Order should have 0 items after undo")
	}
}

func TestSubmitOrderCommand(t *testing.T) {
	order := NewOrder()
	order.AddItem("Pizza")

	cmd := NewSubmitOrderCommand(order)
	cmd.Execute()

	if order.GetStatus() != "submitted" {
		t.Errorf("Status = %q; want 'submitted'", order.GetStatus())
	}
}

func TestSubmitOrderCommandUndo(t *testing.T) {
	order := NewOrder()
	order.AddItem("Pizza")

	cmd := NewSubmitOrderCommand(order)
	cmd.Execute()
	cmd.Undo()

	if order.GetStatus() != "new" {
		t.Errorf("Status = %q; want 'new'", order.GetStatus())
	}
}

// Benchmark

func BenchmarkCommandExecute(b *testing.B) {
	editor := NewTextEditor()

	for i := 0; i < b.N; i++ {
		cmd := NewWriteCommand(editor, "x")
		cmd.Execute()
	}
}

func BenchmarkCommandHistory(b *testing.B) {
	editor := NewTextEditor()
	history := NewCommandHistory()

	for i := 0; i < b.N; i++ {
		history.Execute(NewWriteCommand(editor, "x"))
	}
}
