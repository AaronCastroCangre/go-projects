// Package main demonstrates the Command pattern
// Command encapsulates a request as an object
package main

import (
	"fmt"
	"strings"
)

// ===================
// Command Interface
// ===================

// Command interface that all commands must implement
type Command interface {
	Execute() string
	Undo() string
	GetName() string
}

// ===================
// Receiver
// ===================

// TextEditor is the receiver that performs actual operations
type TextEditor struct {
	content  string
	clipboard string
}

func NewTextEditor() *TextEditor {
	return &TextEditor{}
}

func (e *TextEditor) Write(text string) {
	e.content += text
}

func (e *TextEditor) Delete(length int) string {
	if length > len(e.content) {
		length = len(e.content)
	}
	deleted := e.content[len(e.content)-length:]
	e.content = e.content[:len(e.content)-length]
	return deleted
}

func (e *TextEditor) GetContent() string {
	return e.content
}

func (e *TextEditor) SetContent(content string) {
	e.content = content
}

func (e *TextEditor) Copy(start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(e.content) {
		end = len(e.content)
	}
	e.clipboard = e.content[start:end]
	return e.clipboard
}

func (e *TextEditor) GetClipboard() string {
	return e.clipboard
}

// ===================
// Concrete Commands
// ===================

// WriteCommand writes text
type WriteCommand struct {
	editor *TextEditor
	text   string
}

func NewWriteCommand(editor *TextEditor, text string) *WriteCommand {
	return &WriteCommand{editor: editor, text: text}
}

func (c *WriteCommand) Execute() string {
	c.editor.Write(c.text)
	return fmt.Sprintf("Wrote: %q", c.text)
}

func (c *WriteCommand) Undo() string {
	c.editor.Delete(len(c.text))
	return fmt.Sprintf("Undid write: %q", c.text)
}

func (c *WriteCommand) GetName() string {
	return "Write"
}

// DeleteCommand deletes text
type DeleteCommand struct {
	editor      *TextEditor
	length      int
	deletedText string
}

func NewDeleteCommand(editor *TextEditor, length int) *DeleteCommand {
	return &DeleteCommand{editor: editor, length: length}
}

func (c *DeleteCommand) Execute() string {
	c.deletedText = c.editor.Delete(c.length)
	return fmt.Sprintf("Deleted: %q", c.deletedText)
}

func (c *DeleteCommand) Undo() string {
	c.editor.Write(c.deletedText)
	return fmt.Sprintf("Restored: %q", c.deletedText)
}

func (c *DeleteCommand) GetName() string {
	return "Delete"
}

// CopyCommand copies text to clipboard
type CopyCommand struct {
	editor *TextEditor
	start  int
	end    int
}

func NewCopyCommand(editor *TextEditor, start, end int) *CopyCommand {
	return &CopyCommand{editor: editor, start: start, end: end}
}

func (c *CopyCommand) Execute() string {
	copied := c.editor.Copy(c.start, c.end)
	return fmt.Sprintf("Copied: %q", copied)
}

func (c *CopyCommand) Undo() string {
	return "Copy cannot be undone"
}

func (c *CopyCommand) GetName() string {
	return "Copy"
}

// PasteCommand pastes from clipboard
type PasteCommand struct {
	editor     *TextEditor
	pastedText string
}

func NewPasteCommand(editor *TextEditor) *PasteCommand {
	return &PasteCommand{editor: editor}
}

func (c *PasteCommand) Execute() string {
	c.pastedText = c.editor.GetClipboard()
	c.editor.Write(c.pastedText)
	return fmt.Sprintf("Pasted: %q", c.pastedText)
}

func (c *PasteCommand) Undo() string {
	c.editor.Delete(len(c.pastedText))
	return fmt.Sprintf("Undid paste: %q", c.pastedText)
}

func (c *PasteCommand) GetName() string {
	return "Paste"
}

// ===================
// Invoker
// ===================

// CommandHistory tracks executed commands
type CommandHistory struct {
	history []Command
	current int
}

func NewCommandHistory() *CommandHistory {
	return &CommandHistory{
		history: []Command{},
		current: -1,
	}
}

func (h *CommandHistory) Execute(cmd Command) string {
	// Remove any commands after current position (for redo)
	if h.current < len(h.history)-1 {
		h.history = h.history[:h.current+1]
	}

	result := cmd.Execute()
	h.history = append(h.history, cmd)
	h.current = len(h.history) - 1
	return result
}

func (h *CommandHistory) Undo() string {
	if h.current < 0 {
		return "Nothing to undo"
	}

	cmd := h.history[h.current]
	result := cmd.Undo()
	h.current--
	return result
}

func (h *CommandHistory) Redo() string {
	if h.current >= len(h.history)-1 {
		return "Nothing to redo"
	}

	h.current++
	cmd := h.history[h.current]
	return cmd.Execute()
}

func (h *CommandHistory) GetHistory() []string {
	names := make([]string, len(h.history))
	for i, cmd := range h.history {
		marker := ""
		if i == h.current {
			marker = " <--"
		}
		names[i] = fmt.Sprintf("%d. %s%s", i+1, cmd.GetName(), marker)
	}
	return names
}

// ===================
// Remote Control Example
// ===================

// Light is a receiver
type Light struct {
	name string
	on   bool
}

func NewLight(name string) *Light {
	return &Light{name: name}
}

func (l *Light) TurnOn() string {
	l.on = true
	return fmt.Sprintf("%s light is ON", l.name)
}

func (l *Light) TurnOff() string {
	l.on = false
	return fmt.Sprintf("%s light is OFF", l.name)
}

func (l *Light) IsOn() bool {
	return l.on
}

// LightOnCommand turns light on
type LightOnCommand struct {
	light *Light
}

func NewLightOnCommand(light *Light) *LightOnCommand {
	return &LightOnCommand{light: light}
}

func (c *LightOnCommand) Execute() string {
	return c.light.TurnOn()
}

func (c *LightOnCommand) Undo() string {
	return c.light.TurnOff()
}

func (c *LightOnCommand) GetName() string {
	return "Light On"
}

// LightOffCommand turns light off
type LightOffCommand struct {
	light *Light
}

func NewLightOffCommand(light *Light) *LightOffCommand {
	return &LightOffCommand{light: light}
}

func (c *LightOffCommand) Execute() string {
	return c.light.TurnOff()
}

func (c *LightOffCommand) Undo() string {
	return c.light.TurnOn()
}

func (c *LightOffCommand) GetName() string {
	return "Light Off"
}

// RemoteControl is the invoker
type RemoteControl struct {
	slots   map[int]Command
	history []Command
}

func NewRemoteControl() *RemoteControl {
	return &RemoteControl{
		slots:   make(map[int]Command),
		history: []Command{},
	}
}

func (r *RemoteControl) SetCommand(slot int, cmd Command) {
	r.slots[slot] = cmd
}

func (r *RemoteControl) PressButton(slot int) string {
	if cmd, ok := r.slots[slot]; ok {
		r.history = append(r.history, cmd)
		return cmd.Execute()
	}
	return "No command assigned"
}

func (r *RemoteControl) PressUndo() string {
	if len(r.history) == 0 {
		return "Nothing to undo"
	}
	lastCmd := r.history[len(r.history)-1]
	r.history = r.history[:len(r.history)-1]
	return lastCmd.Undo()
}

// ===================
// Macro Command
// ===================

// MacroCommand executes multiple commands
type MacroCommand struct {
	name     string
	commands []Command
}

func NewMacroCommand(name string, commands ...Command) *MacroCommand {
	return &MacroCommand{name: name, commands: commands}
}

func (m *MacroCommand) Execute() string {
	results := []string{}
	for _, cmd := range m.commands {
		results = append(results, cmd.Execute())
	}
	return strings.Join(results, "; ")
}

func (m *MacroCommand) Undo() string {
	results := []string{}
	// Undo in reverse order
	for i := len(m.commands) - 1; i >= 0; i-- {
		results = append(results, m.commands[i].Undo())
	}
	return strings.Join(results, "; ")
}

func (m *MacroCommand) GetName() string {
	return m.name
}

// ===================
// Order System Example
// ===================

// Order represents a restaurant order
type Order struct {
	items  []string
	status string
}

func NewOrder() *Order {
	return &Order{items: []string{}, status: "new"}
}

func (o *Order) AddItem(item string) {
	o.items = append(o.items, item)
}

func (o *Order) RemoveItem(item string) {
	for i, it := range o.items {
		if it == item {
			o.items = append(o.items[:i], o.items[i+1:]...)
			return
		}
	}
}

func (o *Order) GetItems() []string {
	return o.items
}

func (o *Order) SetStatus(status string) {
	o.status = status
}

func (o *Order) GetStatus() string {
	return o.status
}

// AddItemCommand adds item to order
type AddItemCommand struct {
	order *Order
	item  string
}

func NewAddItemCommand(order *Order, item string) *AddItemCommand {
	return &AddItemCommand{order: order, item: item}
}

func (c *AddItemCommand) Execute() string {
	c.order.AddItem(c.item)
	return fmt.Sprintf("Added %s to order", c.item)
}

func (c *AddItemCommand) Undo() string {
	c.order.RemoveItem(c.item)
	return fmt.Sprintf("Removed %s from order", c.item)
}

func (c *AddItemCommand) GetName() string {
	return "Add Item"
}

// SubmitOrderCommand submits the order
type SubmitOrderCommand struct {
	order         *Order
	previousStatus string
}

func NewSubmitOrderCommand(order *Order) *SubmitOrderCommand {
	return &SubmitOrderCommand{order: order}
}

func (c *SubmitOrderCommand) Execute() string {
	c.previousStatus = c.order.GetStatus()
	c.order.SetStatus("submitted")
	return fmt.Sprintf("Order submitted with %d items", len(c.order.GetItems()))
}

func (c *SubmitOrderCommand) Undo() string {
	c.order.SetStatus(c.previousStatus)
	return "Order submission cancelled"
}

func (c *SubmitOrderCommand) GetName() string {
	return "Submit Order"
}

func main() {
	fmt.Println("=== Command Pattern ===")
	fmt.Println("Encapsulate a request as an object")
	fmt.Println()

	// ===================
	// Text Editor Example
	// ===================
	fmt.Println("=== Text Editor with Undo/Redo ===")

	editor := NewTextEditor()
	history := NewCommandHistory()

	fmt.Println(history.Execute(NewWriteCommand(editor, "Hello ")))
	fmt.Println(history.Execute(NewWriteCommand(editor, "World")))
	fmt.Printf("Content: %q\n", editor.GetContent())

	fmt.Println(history.Execute(NewCopyCommand(editor, 0, 5)))
	fmt.Println(history.Execute(NewPasteCommand(editor)))
	fmt.Printf("Content: %q\n", editor.GetContent())

	fmt.Println("\nUndo operations:")
	fmt.Println(history.Undo())
	fmt.Printf("Content: %q\n", editor.GetContent())

	fmt.Println(history.Undo())
	fmt.Printf("Content: %q\n", editor.GetContent())

	fmt.Println("\nRedo:")
	fmt.Println(history.Redo())
	fmt.Printf("Content: %q\n", editor.GetContent())

	fmt.Printf("\nCommand history: %v\n", history.GetHistory())

	// ===================
	// Remote Control Example
	// ===================
	fmt.Println("\n=== Remote Control ===")

	livingRoomLight := NewLight("Living Room")
	bedroomLight := NewLight("Bedroom")

	remote := NewRemoteControl()
	remote.SetCommand(1, NewLightOnCommand(livingRoomLight))
	remote.SetCommand(2, NewLightOffCommand(livingRoomLight))
	remote.SetCommand(3, NewLightOnCommand(bedroomLight))

	fmt.Println(remote.PressButton(1))
	fmt.Println(remote.PressButton(3))
	fmt.Println(remote.PressUndo())
	fmt.Printf("Bedroom light is on: %v\n", bedroomLight.IsOn())

	// ===================
	// Macro Command Example
	// ===================
	fmt.Println("\n=== Macro Command ===")

	kitchenLight := NewLight("Kitchen")
	garageLight := NewLight("Garage")

	partyMode := NewMacroCommand("Party Mode",
		NewLightOnCommand(livingRoomLight),
		NewLightOnCommand(kitchenLight),
		NewLightOnCommand(garageLight),
	)

	fmt.Println("Executing party mode:")
	fmt.Println(partyMode.Execute())

	fmt.Println("\nUndo party mode:")
	fmt.Println(partyMode.Undo())

	// ===================
	// Order System Example
	// ===================
	fmt.Println("\n=== Restaurant Order System ===")

	order := NewOrder()
	orderHistory := NewCommandHistory()

	fmt.Println(orderHistory.Execute(NewAddItemCommand(order, "Pizza")))
	fmt.Println(orderHistory.Execute(NewAddItemCommand(order, "Salad")))
	fmt.Println(orderHistory.Execute(NewAddItemCommand(order, "Soda")))

	fmt.Printf("Order items: %v\n", order.GetItems())

	fmt.Println("\nOops, remove salad:")
	fmt.Println(orderHistory.Undo())
	fmt.Printf("Order items: %v\n", order.GetItems())

	fmt.Println(orderHistory.Execute(NewSubmitOrderCommand(order)))
	fmt.Printf("Order status: %s\n", order.GetStatus())
}
