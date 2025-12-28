package main

import (
	"strings"
	"testing"
)

func TestVendingMachineInitialState(t *testing.T) {
	vm := NewVendingMachine()

	if vm.GetState().GetStateName() != "Idle" {
		t.Errorf("Initial state = %q; want 'Idle'", vm.GetState().GetStateName())
	}
}

func TestVendingMachineInsertCoin(t *testing.T) {
	vm := NewVendingMachine()

	result := vm.InsertCoin(100)

	if !strings.Contains(result, "100") {
		t.Error("Result should mention inserted amount")
	}

	if vm.GetBalance() != 100 {
		t.Errorf("Balance = %d; want 100", vm.GetBalance())
	}

	if vm.GetState().GetStateName() != "HasMoney" {
		t.Errorf("State = %q; want 'HasMoney'", vm.GetState().GetStateName())
	}
}

func TestVendingMachineSelectWithoutMoney(t *testing.T) {
	vm := NewVendingMachine()

	result := vm.SelectProduct("Soda")

	if !strings.Contains(result, "insert coins") {
		t.Error("Should prompt to insert coins")
	}
}

func TestVendingMachineSelectInsufficientFunds(t *testing.T) {
	vm := NewVendingMachine()
	vm.InsertCoin(50)

	result := vm.SelectProduct("Soda") // Costs 150

	if !strings.Contains(result, "Insufficient") {
		t.Error("Should indicate insufficient funds")
	}
}

func TestVendingMachineSelectNonExistent(t *testing.T) {
	vm := NewVendingMachine()
	vm.InsertCoin(200)

	result := vm.SelectProduct("Pizza")

	if !strings.Contains(result, "not available") {
		t.Error("Should indicate product not available")
	}
}

func TestVendingMachineFullTransaction(t *testing.T) {
	vm := NewVendingMachine()

	vm.InsertCoin(100)
	vm.InsertCoin(100)

	result := vm.SelectProduct("Soda") // 150 cents
	if !strings.Contains(result, "Selected Soda") {
		t.Error("Should confirm selection")
	}

	if vm.GetState().GetStateName() != "Dispensing" {
		t.Errorf("State = %q; want 'Dispensing'", vm.GetState().GetStateName())
	}

	result = vm.Dispense()
	if !strings.Contains(result, "Dispensing Soda") {
		t.Error("Should dispense soda")
	}

	if !strings.Contains(result, "50 cents change") {
		t.Error("Should return change")
	}
}

func TestVendingMachineDispenseBeforeSelect(t *testing.T) {
	vm := NewVendingMachine()
	vm.InsertCoin(200)

	result := vm.Dispense()

	if !strings.Contains(result, "select a product") {
		t.Error("Should prompt to select product")
	}
}

func TestIdleState(t *testing.T) {
	vm := NewVendingMachine()
	state := NewIdleState(vm)

	if state.GetStateName() != "Idle" {
		t.Errorf("GetStateName() = %q; want 'Idle'", state.GetStateName())
	}
}

func TestDocumentInitialState(t *testing.T) {
	doc := NewDocument("Test")

	if doc.GetStateName() != "Draft" {
		t.Errorf("Initial state = %q; want 'Draft'", doc.GetStateName())
	}
}

func TestDocumentEditInDraft(t *testing.T) {
	doc := NewDocument("Test")

	result := doc.Edit("New content")

	if !strings.Contains(result, "edited") {
		t.Error("Should confirm edit")
	}

	if doc.GetContent() != "New content" {
		t.Error("Content should be updated")
	}
}

func TestDocumentCannotPublishDraft(t *testing.T) {
	doc := NewDocument("Test")

	result := doc.Publish()

	if !strings.Contains(result, "Cannot publish") {
		t.Error("Should not allow direct publish")
	}

	if doc.GetStateName() != "Draft" {
		t.Error("State should remain Draft")
	}
}

func TestDocumentReviewWorkflow(t *testing.T) {
	doc := NewDocument("Test")

	doc.Review()
	if doc.GetStateName() != "Review" {
		t.Errorf("State = %q; want 'Review'", doc.GetStateName())
	}

	// Cannot edit in review
	result := doc.Edit("Change")
	if !strings.Contains(result, "Cannot edit") {
		t.Error("Should not allow edit during review")
	}
}

func TestDocumentPublishWorkflow(t *testing.T) {
	doc := NewDocument("Test")

	doc.Review()
	doc.Publish()

	if doc.GetStateName() != "Published" {
		t.Errorf("State = %q; want 'Published'", doc.GetStateName())
	}
}

func TestDocumentRejectWorkflow(t *testing.T) {
	doc := NewDocument("Test")

	doc.Review()
	doc.Reject("Needs work")

	if doc.GetStateName() != "Draft" {
		t.Errorf("State = %q; want 'Draft'", doc.GetStateName())
	}
}

func TestTrafficLightInitialState(t *testing.T) {
	light := NewTrafficLight()

	if light.GetColor() != "Red" {
		t.Errorf("Initial color = %q; want 'Red'", light.GetColor())
	}
}

func TestTrafficLightCycle(t *testing.T) {
	light := NewTrafficLight()

	light.Change() // Red -> Green
	if light.GetColor() != "Green" {
		t.Errorf("Color = %q; want 'Green'", light.GetColor())
	}

	light.Change() // Green -> Yellow
	if light.GetColor() != "Yellow" {
		t.Errorf("Color = %q; want 'Yellow'", light.GetColor())
	}

	light.Change() // Yellow -> Red
	if light.GetColor() != "Red" {
		t.Errorf("Color = %q; want 'Red'", light.GetColor())
	}
}

func TestTrafficLightFullCycle(t *testing.T) {
	light := NewTrafficLight()

	colors := []string{"Red", "Green", "Yellow", "Red"}
	for i, expected := range colors {
		if light.GetColor() != expected {
			t.Errorf("At step %d: color = %q; want %q", i, light.GetColor(), expected)
		}
		if i < len(colors)-1 {
			light.Change()
		}
	}
}

func TestAudioPlayerInitialState(t *testing.T) {
	player := NewAudioPlayer()

	if player.GetStateName() != "Stopped" {
		t.Errorf("Initial state = %q; want 'Stopped'", player.GetStateName())
	}
}

func TestAudioPlayerPlay(t *testing.T) {
	player := NewAudioPlayer()
	player.SetTrack("Test.mp3")

	result := player.Play()

	if !strings.Contains(result, "Playing") {
		t.Error("Should indicate playing")
	}

	if player.GetStateName() != "Playing" {
		t.Errorf("State = %q; want 'Playing'", player.GetStateName())
	}
}

func TestAudioPlayerPauseWhenStopped(t *testing.T) {
	player := NewAudioPlayer()

	result := player.Pause()

	if !strings.Contains(result, "Cannot pause") {
		t.Error("Should not allow pause when stopped")
	}
}

func TestAudioPlayerPause(t *testing.T) {
	player := NewAudioPlayer()
	player.SetTrack("Test.mp3")
	player.Play()

	result := player.Pause()

	if !strings.Contains(result, "Paused") {
		t.Error("Should indicate paused")
	}

	if player.GetStateName() != "Paused" {
		t.Errorf("State = %q; want 'Paused'", player.GetStateName())
	}
}

func TestAudioPlayerResume(t *testing.T) {
	player := NewAudioPlayer()
	player.SetTrack("Test.mp3")
	player.Play()
	player.Pause()

	result := player.Play()

	if !strings.Contains(result, "Resumed") {
		t.Error("Should indicate resumed")
	}

	if player.GetStateName() != "Playing" {
		t.Errorf("State = %q; want 'Playing'", player.GetStateName())
	}
}

func TestAudioPlayerStop(t *testing.T) {
	player := NewAudioPlayer()
	player.SetTrack("Test.mp3")
	player.Play()

	result := player.Stop()

	if !strings.Contains(result, "Stopped") {
		t.Error("Should indicate stopped")
	}

	if player.GetStateName() != "Stopped" {
		t.Errorf("State = %q; want 'Stopped'", player.GetStateName())
	}
}

func TestAudioPlayerStopFromPaused(t *testing.T) {
	player := NewAudioPlayer()
	player.SetTrack("Test.mp3")
	player.Play()
	player.Pause()

	player.Stop()

	if player.GetStateName() != "Stopped" {
		t.Errorf("State = %q; want 'Stopped'", player.GetStateName())
	}
}

func TestAudioPlayerDoublePlay(t *testing.T) {
	player := NewAudioPlayer()
	player.SetTrack("Test.mp3")
	player.Play()

	result := player.Play()

	if !strings.Contains(result, "Already playing") {
		t.Error("Should indicate already playing")
	}
}

// Benchmark

func BenchmarkStateTransitions(b *testing.B) {
	vm := NewVendingMachine()

	for i := 0; i < b.N; i++ {
		vm.InsertCoin(200)
		vm.SelectProduct("Soda")
		vm.Dispense()
	}
}

func BenchmarkTrafficLightCycle(b *testing.B) {
	light := NewTrafficLight()

	for i := 0; i < b.N; i++ {
		light.Change()
	}
}

func BenchmarkAudioPlayerTransitions(b *testing.B) {
	player := NewAudioPlayer()
	player.SetTrack("Test.mp3")

	for i := 0; i < b.N; i++ {
		player.Play()
		player.Pause()
		player.Play()
		player.Stop()
	}
}
