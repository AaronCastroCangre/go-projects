// Package main demonstrates the Facade pattern
// Facade provides a simplified interface to a complex subsystem
package main

import (
	"fmt"
	"strings"
)

// ===================
// Complex Subsystem Components
// ===================

// VideoFile represents a video file
type VideoFile struct {
	filename string
	format   string
}

func NewVideoFile(filename string) *VideoFile {
	parts := strings.Split(filename, ".")
	format := "unknown"
	if len(parts) > 1 {
		format = parts[len(parts)-1]
	}
	return &VideoFile{filename: filename, format: format}
}

func (v *VideoFile) GetFormat() string {
	return v.format
}

func (v *VideoFile) GetFilename() string {
	return v.filename
}

// Codec handles encoding/decoding
type Codec interface {
	Encode(data string) string
	Decode(data string) string
	GetType() string
}

// MPEG4Codec implements Codec
type MPEG4Codec struct{}

func (m *MPEG4Codec) Encode(data string) string {
	return fmt.Sprintf("[MPEG4 Encoded: %s]", data)
}

func (m *MPEG4Codec) Decode(data string) string {
	return fmt.Sprintf("[MPEG4 Decoded: %s]", data)
}

func (m *MPEG4Codec) GetType() string {
	return "mpeg4"
}

// OggCodec implements Codec
type OggCodec struct{}

func (o *OggCodec) Encode(data string) string {
	return fmt.Sprintf("[OGG Encoded: %s]", data)
}

func (o *OggCodec) Decode(data string) string {
	return fmt.Sprintf("[OGG Decoded: %s]", data)
}

func (o *OggCodec) GetType() string {
	return "ogg"
}

// CodecFactory creates appropriate codec
type CodecFactory struct{}

func (c *CodecFactory) Extract(file *VideoFile) Codec {
	switch file.GetFormat() {
	case "mp4":
		return &MPEG4Codec{}
	case "ogg":
		return &OggCodec{}
	default:
		return &MPEG4Codec{}
	}
}

// BitrateReader reads bitrate
type BitrateReader struct{}

func (b *BitrateReader) Read(filename string, codec Codec) string {
	return fmt.Sprintf("Reading bitrate of %s using %s codec", filename, codec.GetType())
}

func (b *BitrateReader) Convert(buffer, codec string) string {
	return fmt.Sprintf("Converting buffer using %s", codec)
}

// AudioMixer mixes audio
type AudioMixer struct{}

func (a *AudioMixer) Fix(result string) string {
	return fmt.Sprintf("Fixing audio: %s", result)
}

// ===================
// Facade
// ===================

// VideoConverterFacade simplifies video conversion
type VideoConverterFacade struct {
	codecFactory  *CodecFactory
	bitrateReader *BitrateReader
	audioMixer    *AudioMixer
}

func NewVideoConverterFacade() *VideoConverterFacade {
	return &VideoConverterFacade{
		codecFactory:  &CodecFactory{},
		bitrateReader: &BitrateReader{},
		audioMixer:    &AudioMixer{},
	}
}

func (v *VideoConverterFacade) Convert(filename, format string) string {
	steps := []string{}

	// Step 1: Load file
	file := NewVideoFile(filename)
	steps = append(steps, fmt.Sprintf("1. Loading file: %s", file.GetFilename()))

	// Step 2: Extract codec
	sourceCodec := v.codecFactory.Extract(file)
	steps = append(steps, fmt.Sprintf("2. Extracting codec: %s", sourceCodec.GetType()))

	// Step 3: Read bitrate
	buffer := v.bitrateReader.Read(filename, sourceCodec)
	steps = append(steps, fmt.Sprintf("3. %s", buffer))

	// Step 4: Get destination codec
	var destCodec Codec
	if format == "mp4" {
		destCodec = &MPEG4Codec{}
	} else {
		destCodec = &OggCodec{}
	}
	steps = append(steps, fmt.Sprintf("4. Destination codec: %s", destCodec.GetType()))

	// Step 5: Convert
	converted := v.bitrateReader.Convert(buffer, destCodec.GetType())
	steps = append(steps, fmt.Sprintf("5. %s", converted))

	// Step 6: Fix audio
	result := v.audioMixer.Fix(converted)
	steps = append(steps, fmt.Sprintf("6. %s", result))

	return strings.Join(steps, "\n")
}

// ===================
// Computer Facade Example
// ===================

// CPU component
type CPU struct{}

func (c *CPU) Freeze() string      { return "CPU: Freezing processor" }
func (c *CPU) Jump(addr int) string { return fmt.Sprintf("CPU: Jumping to address %d", addr) }
func (c *CPU) Execute() string     { return "CPU: Executing instructions" }

// Memory component
type Memory struct {
	data map[int]string
}

func NewMemory() *Memory {
	return &Memory{data: make(map[int]string)}
}

func (m *Memory) Load(addr int, data string) string {
	m.data[addr] = data
	return fmt.Sprintf("Memory: Loading '%s' at address %d", data, addr)
}

// HardDrive component
type HardDrive struct{}

func (h *HardDrive) Read(lba, size int) string {
	return fmt.Sprintf("HardDrive: Reading %d bytes from sector %d", size, lba)
}

// ComputerFacade simplifies computer startup
type ComputerFacade struct {
	cpu       *CPU
	memory    *Memory
	hardDrive *HardDrive
}

func NewComputerFacade() *ComputerFacade {
	return &ComputerFacade{
		cpu:       &CPU{},
		memory:    NewMemory(),
		hardDrive: &HardDrive{},
	}
}

func (c *ComputerFacade) Start() []string {
	steps := []string{}
	steps = append(steps, c.cpu.Freeze())
	steps = append(steps, c.memory.Load(0, "BOOT_SECTOR"))
	steps = append(steps, c.hardDrive.Read(0, 4096))
	steps = append(steps, c.cpu.Jump(0))
	steps = append(steps, c.cpu.Execute())
	return steps
}

// ===================
// Home Theater Facade
// ===================

// Amplifier component
type Amplifier struct {
	volume int
}

func (a *Amplifier) On() string  { return "Amplifier: ON" }
func (a *Amplifier) Off() string { return "Amplifier: OFF" }
func (a *Amplifier) SetVolume(level int) string {
	a.volume = level
	return fmt.Sprintf("Amplifier: Volume set to %d", level)
}

// DVDPlayer component
type DVDPlayer struct {
	movie string
}

func (d *DVDPlayer) On() string  { return "DVD Player: ON" }
func (d *DVDPlayer) Off() string { return "DVD Player: OFF" }
func (d *DVDPlayer) Play(movie string) string {
	d.movie = movie
	return fmt.Sprintf("DVD Player: Playing '%s'", movie)
}
func (d *DVDPlayer) Stop() string {
	return "DVD Player: Stopped"
}

// Projector component
type Projector struct{}

func (p *Projector) On() string         { return "Projector: ON" }
func (p *Projector) Off() string        { return "Projector: OFF" }
func (p *Projector) WideScreenMode() string { return "Projector: Widescreen mode" }

// Lights component
type Lights struct {
	brightness int
}

func (l *Lights) Dim(level int) string {
	l.brightness = level
	return fmt.Sprintf("Lights: Dimmed to %d%%", level)
}

func (l *Lights) On() string {
	l.brightness = 100
	return "Lights: ON (100%)"
}

// PopcornPopper component
type PopcornPopper struct{}

func (p *PopcornPopper) On() string  { return "Popcorn Popper: ON" }
func (p *PopcornPopper) Off() string { return "Popcorn Popper: OFF" }
func (p *PopcornPopper) Pop() string { return "Popcorn Popper: Popping!" }

// HomeTheaterFacade simplifies home theater operations
type HomeTheaterFacade struct {
	amp       *Amplifier
	dvd       *DVDPlayer
	projector *Projector
	lights    *Lights
	popcorn   *PopcornPopper
}

func NewHomeTheaterFacade() *HomeTheaterFacade {
	return &HomeTheaterFacade{
		amp:       &Amplifier{},
		dvd:       &DVDPlayer{},
		projector: &Projector{},
		lights:    &Lights{},
		popcorn:   &PopcornPopper{},
	}
}

func (h *HomeTheaterFacade) WatchMovie(movie string) []string {
	steps := []string{"=== Starting Movie Night ==="}
	steps = append(steps, h.popcorn.On())
	steps = append(steps, h.popcorn.Pop())
	steps = append(steps, h.lights.Dim(10))
	steps = append(steps, h.projector.On())
	steps = append(steps, h.projector.WideScreenMode())
	steps = append(steps, h.amp.On())
	steps = append(steps, h.amp.SetVolume(7))
	steps = append(steps, h.dvd.On())
	steps = append(steps, h.dvd.Play(movie))
	return steps
}

func (h *HomeTheaterFacade) EndMovie() []string {
	steps := []string{"=== Ending Movie Night ==="}
	steps = append(steps, h.dvd.Stop())
	steps = append(steps, h.dvd.Off())
	steps = append(steps, h.amp.Off())
	steps = append(steps, h.projector.Off())
	steps = append(steps, h.popcorn.Off())
	steps = append(steps, h.lights.On())
	return steps
}

func main() {
	fmt.Println("=== Facade Pattern ===")
	fmt.Println("Simplified interface to complex subsystem")
	fmt.Println()

	// ===================
	// Video Converter Facade
	// ===================
	fmt.Println("=== Video Converter Facade ===")

	converter := NewVideoConverterFacade()
	result := converter.Convert("video.ogg", "mp4")
	fmt.Println(result)

	// ===================
	// Computer Facade
	// ===================
	fmt.Println("\n=== Computer Facade ===")

	computer := NewComputerFacade()
	steps := computer.Start()
	for _, step := range steps {
		fmt.Println(step)
	}

	// ===================
	// Home Theater Facade
	// ===================
	fmt.Println("\n=== Home Theater Facade ===")

	theater := NewHomeTheaterFacade()

	fmt.Println("\n--- Watch Movie ---")
	for _, step := range theater.WatchMovie("The Matrix") {
		fmt.Println(step)
	}

	fmt.Println("\n--- End Movie ---")
	for _, step := range theater.EndMovie() {
		fmt.Println(step)
	}
}
