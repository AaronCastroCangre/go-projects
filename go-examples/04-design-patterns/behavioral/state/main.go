// Package main demonstrates the State pattern
// State allows object behavior to change with internal state
package main

import (
	"fmt"
)

// ===================
// State Interface
// ===================

// VendingMachineState defines state behavior
type VendingMachineState interface {
	InsertCoin(amount int) string
	SelectProduct(product string) string
	Dispense() string
	GetStateName() string
}

// ===================
// Context
// ===================

// VendingMachine is the context
type VendingMachine struct {
	state    VendingMachineState
	balance  int
	products map[string]int // product -> price
}

func NewVendingMachine() *VendingMachine {
	vm := &VendingMachine{
		balance: 0,
		products: map[string]int{
			"Soda":  150,
			"Chips": 100,
			"Candy": 75,
		},
	}
	vm.state = NewIdleState(vm)
	return vm
}

func (v *VendingMachine) SetState(state VendingMachineState) {
	v.state = state
}

func (v *VendingMachine) GetState() VendingMachineState {
	return v.state
}

func (v *VendingMachine) AddBalance(amount int) {
	v.balance += amount
}

func (v *VendingMachine) GetBalance() int {
	return v.balance
}

func (v *VendingMachine) ResetBalance() {
	v.balance = 0
}

func (v *VendingMachine) GetProductPrice(product string) (int, bool) {
	price, ok := v.products[product]
	return price, ok
}

func (v *VendingMachine) InsertCoin(amount int) string {
	return v.state.InsertCoin(amount)
}

func (v *VendingMachine) SelectProduct(product string) string {
	return v.state.SelectProduct(product)
}

func (v *VendingMachine) Dispense() string {
	return v.state.Dispense()
}

// ===================
// Concrete States
// ===================

// IdleState - waiting for coins
type IdleState struct {
	machine *VendingMachine
}

func NewIdleState(machine *VendingMachine) *IdleState {
	return &IdleState{machine: machine}
}

func (s *IdleState) InsertCoin(amount int) string {
	s.machine.AddBalance(amount)
	s.machine.SetState(NewHasMoneyState(s.machine))
	return fmt.Sprintf("Inserted %d cents. Balance: %d cents", amount, s.machine.GetBalance())
}

func (s *IdleState) SelectProduct(product string) string {
	return "Please insert coins first"
}

func (s *IdleState) Dispense() string {
	return "Please insert coins and select a product"
}

func (s *IdleState) GetStateName() string {
	return "Idle"
}

// HasMoneyState - has money, waiting for selection
type HasMoneyState struct {
	machine *VendingMachine
}

func NewHasMoneyState(machine *VendingMachine) *HasMoneyState {
	return &HasMoneyState{machine: machine}
}

func (s *HasMoneyState) InsertCoin(amount int) string {
	s.machine.AddBalance(amount)
	return fmt.Sprintf("Inserted %d cents. Balance: %d cents", amount, s.machine.GetBalance())
}

func (s *HasMoneyState) SelectProduct(product string) string {
	price, exists := s.machine.GetProductPrice(product)
	if !exists {
		return fmt.Sprintf("Product %s not available", product)
	}

	if s.machine.GetBalance() < price {
		return fmt.Sprintf("Insufficient balance. %s costs %d cents, you have %d cents",
			product, price, s.machine.GetBalance())
	}

	s.machine.SetState(NewDispensingState(s.machine, product, price))
	return fmt.Sprintf("Selected %s for %d cents", product, price)
}

func (s *HasMoneyState) Dispense() string {
	return "Please select a product first"
}

func (s *HasMoneyState) GetStateName() string {
	return "HasMoney"
}

// DispensingState - dispensing product
type DispensingState struct {
	machine *VendingMachine
	product string
	price   int
}

func NewDispensingState(machine *VendingMachine, product string, price int) *DispensingState {
	return &DispensingState{machine: machine, product: product, price: price}
}

func (s *DispensingState) InsertCoin(amount int) string {
	return "Please wait, dispensing product"
}

func (s *DispensingState) SelectProduct(product string) string {
	return "Please wait, dispensing product"
}

func (s *DispensingState) Dispense() string {
	s.machine.AddBalance(-s.price)
	change := s.machine.GetBalance()

	result := fmt.Sprintf("Dispensing %s", s.product)
	if change > 0 {
		result += fmt.Sprintf(". Returning %d cents change", change)
		s.machine.ResetBalance()
	}

	if s.machine.GetBalance() > 0 {
		s.machine.SetState(NewHasMoneyState(s.machine))
	} else {
		s.machine.SetState(NewIdleState(s.machine))
	}

	return result
}

func (s *DispensingState) GetStateName() string {
	return "Dispensing"
}

// ===================
// Document State Example
// ===================

// DocumentState interface
type DocumentState interface {
	Edit(doc *Document) string
	Review(doc *Document) string
	Publish(doc *Document) string
	Reject(doc *Document) string
	GetStateName() string
}

// Document is the context
type Document struct {
	title   string
	content string
	state   DocumentState
}

func NewDocument(title string) *Document {
	doc := &Document{title: title, content: ""}
	doc.state = &DraftState{}
	return doc
}

func (d *Document) SetState(state DocumentState) {
	d.state = state
}

func (d *Document) SetContent(content string) {
	d.content = content
}

func (d *Document) GetContent() string {
	return d.content
}

func (d *Document) GetTitle() string {
	return d.title
}

func (d *Document) Edit(newContent string) string {
	d.content = newContent
	return d.state.Edit(d)
}

func (d *Document) Review() string {
	return d.state.Review(d)
}

func (d *Document) Publish() string {
	return d.state.Publish(d)
}

func (d *Document) Reject(reason string) string {
	return d.state.Reject(d)
}

func (d *Document) GetStateName() string {
	return d.state.GetStateName()
}

// DraftState - document is being edited
type DraftState struct{}

func (s *DraftState) Edit(doc *Document) string {
	return "Document edited in draft"
}

func (s *DraftState) Review(doc *Document) string {
	doc.SetState(&ReviewState{})
	return "Document submitted for review"
}

func (s *DraftState) Publish(doc *Document) string {
	return "Cannot publish draft directly. Submit for review first"
}

func (s *DraftState) Reject(doc *Document) string {
	return "Document is already in draft"
}

func (s *DraftState) GetStateName() string {
	return "Draft"
}

// ReviewState - document is under review
type ReviewState struct{}

func (s *ReviewState) Edit(doc *Document) string {
	return "Cannot edit document under review"
}

func (s *ReviewState) Review(doc *Document) string {
	return "Document is already under review"
}

func (s *ReviewState) Publish(doc *Document) string {
	doc.SetState(&PublishedState{})
	return "Document approved and published"
}

func (s *ReviewState) Reject(doc *Document) string {
	doc.SetState(&DraftState{})
	return "Document rejected, returned to draft"
}

func (s *ReviewState) GetStateName() string {
	return "Review"
}

// PublishedState - document is published
type PublishedState struct{}

func (s *PublishedState) Edit(doc *Document) string {
	return "Cannot edit published document"
}

func (s *PublishedState) Review(doc *Document) string {
	return "Document is already published"
}

func (s *PublishedState) Publish(doc *Document) string {
	return "Document is already published"
}

func (s *PublishedState) Reject(doc *Document) string {
	doc.SetState(&DraftState{})
	return "Document unpublished and returned to draft"
}

func (s *PublishedState) GetStateName() string {
	return "Published"
}

// ===================
// Traffic Light Example
// ===================

// TrafficLightState interface
type TrafficLightState interface {
	Handle(light *TrafficLight) string
	GetColor() string
}

// TrafficLight is the context
type TrafficLight struct {
	state TrafficLightState
}

func NewTrafficLight() *TrafficLight {
	return &TrafficLight{state: &RedLight{}}
}

func (t *TrafficLight) SetState(state TrafficLightState) {
	t.state = state
}

func (t *TrafficLight) Change() string {
	return t.state.Handle(t)
}

func (t *TrafficLight) GetColor() string {
	return t.state.GetColor()
}

// RedLight state
type RedLight struct{}

func (r *RedLight) Handle(light *TrafficLight) string {
	light.SetState(&GreenLight{})
	return "Red -> Green: Cars may go"
}

func (r *RedLight) GetColor() string {
	return "Red"
}

// GreenLight state
type GreenLight struct{}

func (g *GreenLight) Handle(light *TrafficLight) string {
	light.SetState(&YellowLight{})
	return "Green -> Yellow: Prepare to stop"
}

func (g *GreenLight) GetColor() string {
	return "Green"
}

// YellowLight state
type YellowLight struct{}

func (y *YellowLight) Handle(light *TrafficLight) string {
	light.SetState(&RedLight{})
	return "Yellow -> Red: Stop"
}

func (y *YellowLight) GetColor() string {
	return "Yellow"
}

// ===================
// Player State Example
// ===================

// PlayerState interface
type PlayerState interface {
	Play(player *AudioPlayer) string
	Pause(player *AudioPlayer) string
	Stop(player *AudioPlayer) string
	GetStateName() string
}

// AudioPlayer is the context
type AudioPlayer struct {
	state PlayerState
	track string
}

func NewAudioPlayer() *AudioPlayer {
	return &AudioPlayer{state: &StoppedState{}}
}

func (p *AudioPlayer) SetState(state PlayerState) {
	p.state = state
}

func (p *AudioPlayer) SetTrack(track string) {
	p.track = track
}

func (p *AudioPlayer) GetTrack() string {
	return p.track
}

func (p *AudioPlayer) Play() string {
	return p.state.Play(p)
}

func (p *AudioPlayer) Pause() string {
	return p.state.Pause(p)
}

func (p *AudioPlayer) Stop() string {
	return p.state.Stop(p)
}

func (p *AudioPlayer) GetStateName() string {
	return p.state.GetStateName()
}

// StoppedState
type StoppedState struct{}

func (s *StoppedState) Play(player *AudioPlayer) string {
	player.SetState(&PlayingState{})
	return fmt.Sprintf("Playing: %s", player.GetTrack())
}

func (s *StoppedState) Pause(player *AudioPlayer) string {
	return "Cannot pause, player is stopped"
}

func (s *StoppedState) Stop(player *AudioPlayer) string {
	return "Already stopped"
}

func (s *StoppedState) GetStateName() string {
	return "Stopped"
}

// PlayingState
type PlayingState struct{}

func (s *PlayingState) Play(player *AudioPlayer) string {
	return "Already playing"
}

func (s *PlayingState) Pause(player *AudioPlayer) string {
	player.SetState(&PausedState{})
	return fmt.Sprintf("Paused: %s", player.GetTrack())
}

func (s *PlayingState) Stop(player *AudioPlayer) string {
	player.SetState(&StoppedState{})
	return "Stopped"
}

func (s *PlayingState) GetStateName() string {
	return "Playing"
}

// PausedState
type PausedState struct{}

func (s *PausedState) Play(player *AudioPlayer) string {
	player.SetState(&PlayingState{})
	return fmt.Sprintf("Resumed: %s", player.GetTrack())
}

func (s *PausedState) Pause(player *AudioPlayer) string {
	return "Already paused"
}

func (s *PausedState) Stop(player *AudioPlayer) string {
	player.SetState(&StoppedState{})
	return "Stopped"
}

func (s *PausedState) GetStateName() string {
	return "Paused"
}

func main() {
	fmt.Println("=== State Pattern ===")
	fmt.Println("Object behavior changes with internal state")
	fmt.Println()

	// ===================
	// Vending Machine
	// ===================
	fmt.Println("=== Vending Machine ===")

	vm := NewVendingMachine()

	fmt.Printf("State: %s\n", vm.GetState().GetStateName())
	fmt.Println(vm.SelectProduct("Soda"))

	fmt.Println(vm.InsertCoin(100))
	fmt.Printf("State: %s\n", vm.GetState().GetStateName())

	fmt.Println(vm.InsertCoin(100))
	fmt.Println(vm.SelectProduct("Soda"))
	fmt.Printf("State: %s\n", vm.GetState().GetStateName())

	fmt.Println(vm.Dispense())
	fmt.Printf("State: %s\n", vm.GetState().GetStateName())

	// ===================
	// Document Workflow
	// ===================
	fmt.Println("\n=== Document Workflow ===")

	doc := NewDocument("Important Report")
	fmt.Printf("State: %s\n", doc.GetStateName())

	fmt.Println(doc.Edit("Initial content"))
	fmt.Println(doc.Publish()) // Should fail
	fmt.Println(doc.Review())
	fmt.Printf("State: %s\n", doc.GetStateName())

	fmt.Println(doc.Reject("Needs more work"))
	fmt.Printf("State: %s\n", doc.GetStateName())

	fmt.Println(doc.Edit("Revised content"))
	fmt.Println(doc.Review())
	fmt.Println(doc.Publish())
	fmt.Printf("State: %s\n", doc.GetStateName())

	// ===================
	// Traffic Light
	// ===================
	fmt.Println("\n=== Traffic Light ===")

	light := NewTrafficLight()
	fmt.Printf("Current: %s\n", light.GetColor())

	for i := 0; i < 6; i++ {
		result := light.Change()
		fmt.Printf("%s (Now: %s)\n", result, light.GetColor())
	}

	// ===================
	// Audio Player
	// ===================
	fmt.Println("\n=== Audio Player ===")

	player := NewAudioPlayer()
	player.SetTrack("Song.mp3")

	fmt.Printf("State: %s\n", player.GetStateName())
	fmt.Println(player.Pause()) // Should fail

	fmt.Println(player.Play())
	fmt.Printf("State: %s\n", player.GetStateName())

	fmt.Println(player.Pause())
	fmt.Printf("State: %s\n", player.GetStateName())

	fmt.Println(player.Play())
	fmt.Println(player.Stop())
	fmt.Printf("State: %s\n", player.GetStateName())
}
