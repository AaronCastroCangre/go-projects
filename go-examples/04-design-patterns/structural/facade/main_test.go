package main

import (
	"strings"
	"testing"
)

func TestVideoFile(t *testing.T) {
	tests := []struct {
		filename       string
		expectedFormat string
	}{
		{"video.mp4", "mp4"},
		{"movie.ogg", "ogg"},
		{"file.avi", "avi"},
		{"noextension", "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			file := NewVideoFile(tt.filename)
			if file.GetFormat() != tt.expectedFormat {
				t.Errorf("GetFormat() = %q; want %q", file.GetFormat(), tt.expectedFormat)
			}
		})
	}
}

func TestCodecFactory(t *testing.T) {
	factory := &CodecFactory{}

	mp4File := NewVideoFile("test.mp4")
	oggFile := NewVideoFile("test.ogg")
	unknownFile := NewVideoFile("test.xyz")

	mp4Codec := factory.Extract(mp4File)
	if mp4Codec.GetType() != "mpeg4" {
		t.Errorf("mp4 should use mpeg4 codec, got %s", mp4Codec.GetType())
	}

	oggCodec := factory.Extract(oggFile)
	if oggCodec.GetType() != "ogg" {
		t.Errorf("ogg should use ogg codec, got %s", oggCodec.GetType())
	}

	defaultCodec := factory.Extract(unknownFile)
	if defaultCodec.GetType() != "mpeg4" {
		t.Errorf("unknown should default to mpeg4, got %s", defaultCodec.GetType())
	}
}

func TestMPEG4Codec(t *testing.T) {
	codec := &MPEG4Codec{}

	encoded := codec.Encode("test")
	if !strings.Contains(encoded, "MPEG4") {
		t.Error("encoded should contain MPEG4")
	}

	decoded := codec.Decode("test")
	if !strings.Contains(decoded, "MPEG4") {
		t.Error("decoded should contain MPEG4")
	}

	if codec.GetType() != "mpeg4" {
		t.Errorf("GetType() = %q; want mpeg4", codec.GetType())
	}
}

func TestOggCodec(t *testing.T) {
	codec := &OggCodec{}

	encoded := codec.Encode("test")
	if !strings.Contains(encoded, "OGG") {
		t.Error("encoded should contain OGG")
	}

	if codec.GetType() != "ogg" {
		t.Errorf("GetType() = %q; want ogg", codec.GetType())
	}
}

func TestVideoConverterFacade(t *testing.T) {
	facade := NewVideoConverterFacade()

	result := facade.Convert("video.ogg", "mp4")

	if result == "" {
		t.Error("result should not be empty")
	}

	// Check that all steps are included
	expectedSteps := []string{
		"Loading file",
		"Extracting codec",
		"Reading bitrate",
		"Destination codec",
		"Converting",
		"Fixing audio",
	}

	for _, step := range expectedSteps {
		if !strings.Contains(result, step) {
			t.Errorf("result should contain '%s'", step)
		}
	}
}

func TestCPU(t *testing.T) {
	cpu := &CPU{}

	freeze := cpu.Freeze()
	if !strings.Contains(freeze, "Freezing") {
		t.Error("Freeze should mention freezing")
	}

	jump := cpu.Jump(100)
	if !strings.Contains(jump, "100") {
		t.Error("Jump should contain address")
	}

	execute := cpu.Execute()
	if !strings.Contains(execute, "Executing") {
		t.Error("Execute should mention executing")
	}
}

func TestMemory(t *testing.T) {
	memory := NewMemory()

	result := memory.Load(0, "BOOT")

	if !strings.Contains(result, "BOOT") {
		t.Error("Load should contain data")
	}

	if memory.data[0] != "BOOT" {
		t.Error("data should be stored at address")
	}
}

func TestHardDrive(t *testing.T) {
	hd := &HardDrive{}

	result := hd.Read(0, 4096)

	if !strings.Contains(result, "4096") {
		t.Error("Read should contain size")
	}
}

func TestComputerFacade(t *testing.T) {
	computer := NewComputerFacade()

	steps := computer.Start()

	if len(steps) != 5 {
		t.Errorf("expected 5 steps, got %d", len(steps))
	}

	// Verify order
	if !strings.Contains(steps[0], "Freezing") {
		t.Error("first step should be freeze")
	}

	if !strings.Contains(steps[4], "Executing") {
		t.Error("last step should be execute")
	}
}

func TestAmplifier(t *testing.T) {
	amp := &Amplifier{}

	on := amp.On()
	if !strings.Contains(on, "ON") {
		t.Error("On should contain ON")
	}

	vol := amp.SetVolume(10)
	if !strings.Contains(vol, "10") {
		t.Error("SetVolume should contain level")
	}

	if amp.volume != 10 {
		t.Errorf("volume = %d; want 10", amp.volume)
	}
}

func TestDVDPlayer(t *testing.T) {
	dvd := &DVDPlayer{}

	play := dvd.Play("Test Movie")
	if !strings.Contains(play, "Test Movie") {
		t.Error("Play should contain movie name")
	}

	if dvd.movie != "Test Movie" {
		t.Errorf("movie = %q; want 'Test Movie'", dvd.movie)
	}
}

func TestLights(t *testing.T) {
	lights := &Lights{}

	dim := lights.Dim(20)
	if !strings.Contains(dim, "20") {
		t.Error("Dim should contain level")
	}

	if lights.brightness != 20 {
		t.Errorf("brightness = %d; want 20", lights.brightness)
	}

	on := lights.On()
	if !strings.Contains(on, "100") {
		t.Error("On should set to 100%")
	}
}

func TestHomeTheaterFacadeWatchMovie(t *testing.T) {
	theater := NewHomeTheaterFacade()

	steps := theater.WatchMovie("The Matrix")

	if len(steps) < 9 {
		t.Errorf("expected at least 9 steps, got %d", len(steps))
	}

	// Check key steps
	found := map[string]bool{
		"Popcorn":   false,
		"Lights":    false,
		"Projector": false,
		"Amplifier": false,
		"DVD":       false,
		"Matrix":    false,
	}

	for _, step := range steps {
		for key := range found {
			if strings.Contains(step, key) {
				found[key] = true
			}
		}
	}

	for key, value := range found {
		if !value {
			t.Errorf("missing step containing '%s'", key)
		}
	}
}

func TestHomeTheaterFacadeEndMovie(t *testing.T) {
	theater := NewHomeTheaterFacade()

	steps := theater.EndMovie()

	if len(steps) < 6 {
		t.Errorf("expected at least 6 steps, got %d", len(steps))
	}

	// Check that devices are turned off
	offCount := 0
	for _, step := range steps {
		if strings.Contains(step, "OFF") || strings.Contains(step, "Stopped") || strings.Contains(step, "ON (100%)") {
			offCount++
		}
	}

	if offCount < 4 {
		t.Errorf("expected at least 4 off/stopped steps, got %d", offCount)
	}
}

// Benchmark

func BenchmarkVideoConverter(b *testing.B) {
	facade := NewVideoConverterFacade()

	for i := 0; i < b.N; i++ {
		facade.Convert("video.ogg", "mp4")
	}
}

func BenchmarkComputerStart(b *testing.B) {
	computer := NewComputerFacade()

	for i := 0; i < b.N; i++ {
		computer.Start()
	}
}

func BenchmarkHomeTheaterWatchMovie(b *testing.B) {
	theater := NewHomeTheaterFacade()

	for i := 0; i < b.N; i++ {
		theater.WatchMovie("Test")
	}
}
