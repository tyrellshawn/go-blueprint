// Package opentui provides a compatibility layer for OpenTui
// When OpenTui system libraries are not available, this provides
// a basic implementation using standard Go libraries
package opentui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// RGBA represents a color with red, green, blue, and alpha components.
// Each component is a float32 value between 0.0 and 1.0.
type RGBA struct {
	R, G, B, A float32
}

// NewRGBA creates a new RGBA color.
func NewRGBA(r, g, b, a float32) RGBA {
	return RGBA{R: r, G: g, B: b, A: a}
}

// NewRGB creates a new RGBA color with alpha set to 1.0 (fully opaque).
func NewRGB(r, g, b float32) RGBA {
	return RGBA{R: r, G: g, B: b, A: 1.0}
}

// Common colors
var (
	Black       = NewRGB(0, 0, 0)
	White       = NewRGB(1, 1, 1)
	Red         = NewRGB(1, 0, 0)
	Green       = NewRGB(0, 1, 0)
	Blue        = NewRGB(0, 0, 1)
	Yellow      = NewRGB(1, 1, 0)
	Cyan        = NewRGB(0, 1, 1)
	Magenta     = NewRGB(1, 0, 1)
	Gray        = NewRGB(0.5, 0.5, 0.5)
	Transparent = NewRGBA(0, 0, 0, 0)
)

// Text attributes constants
const (
	AttrBold      uint8 = 1 << 0
	AttrDim       uint8 = 1 << 1
	AttrItalic    uint8 = 1 << 2
	AttrUnderline uint8 = 1 << 3
	AttrBlink     uint8 = 1 << 4
	AttrReverse   uint8 = 1 << 5
	AttrStrike    uint8 = 1 << 6
)

// Width method constants
const (
	WidthMethodWCWidth = 0
	WidthMethodUnicode = 1
)

// Cell represents a single terminal cell
type Cell struct {
	Char       rune
	Foreground RGBA
	Background RGBA
	Attributes uint8
}

// Buffer represents a 2D array of terminal cells
type Buffer struct {
	width, height uint32
	cells         [][]Cell
}

// NewBuffer creates a new buffer with the specified dimensions
func NewBuffer(width, height uint32, respectAlpha bool, widthMethod uint8) *Buffer {
	cells := make([][]Cell, height)
	for i := range cells {
		cells[i] = make([]Cell, width)
	}
	return &Buffer{
		width:  width,
		height: height,
		cells:  cells,
	}
}

// Close releases buffer resources
func (b *Buffer) Close() error {
	return nil
}

// Clear fills the buffer with the specified background color
func (b *Buffer) Clear(bg RGBA) error {
	for y := uint32(0); y < b.height; y++ {
		for x := uint32(0); x < b.width; x++ {
			b.cells[y][x] = Cell{
				Char:       ' ',
				Foreground: White,
				Background: bg,
				Attributes: 0,
			}
		}
	}
	return nil
}

// DrawText draws text at the specified position
func (b *Buffer) DrawText(text string, x, y uint32, fg RGBA, bg *RGBA, attributes uint8) error {
	if y >= b.height {
		return nil
	}

	background := Black
	if bg != nil {
		background = *bg
	}

	runes := []rune(text)
	for i, char := range runes {
		posX := x + uint32(i)
		if posX >= b.width {
			break
		}
		b.cells[y][posX] = Cell{
			Char:       char,
			Foreground: fg,
			Background: background,
			Attributes: attributes,
		}
	}
	return nil
}

// FillRect fills a rectangular area with color
func (b *Buffer) FillRect(x, y, width, height uint32, bg RGBA) error {
	for dy := uint32(0); dy < height && y+dy < b.height; dy++ {
		for dx := uint32(0); dx < width && x+dx < b.width; dx++ {
			b.cells[y+dy][x+dx].Background = bg
		}
	}
	return nil
}

// Renderer manages terminal output
type Renderer struct {
	width, height uint32
	buffer        *Buffer
}

// NewRenderer creates a new renderer
func NewRenderer(width, height uint32) *Renderer {
	return &Renderer{
		width:  width,
		height: height,
		buffer: NewBuffer(width, height, false, WidthMethodUnicode),
	}
}

// Close releases renderer resources
func (r *Renderer) Close() error {
	if r.buffer != nil {
		r.buffer.Close()
	}
	return nil
}

// GetNextBuffer returns the next buffer for rendering
func (r *Renderer) GetNextBuffer() (*Buffer, error) {
	return r.buffer, nil
}

// Render displays the buffer to the terminal
func (r *Renderer) Render(force bool) error {
	// Simple text-based rendering for compatibility
	for y := uint32(0); y < r.height && y < uint32(len(r.buffer.cells)); y++ {
		line := ""
		for x := uint32(0); x < r.width && x < uint32(len(r.buffer.cells[y])); x++ {
			cell := r.buffer.cells[y][x]
			line += string(cell.Char)
		}
		fmt.Println(strings.TrimRight(line, " "))
	}
	return nil
}

// SetupTerminal sets up the terminal
func (r *Renderer) SetupTerminal(useAlternateScreen bool) error {
	if useAlternateScreen {
		fmt.Print("\x1b[?1049h") // Enter alternate screen
	}
	return nil
}

// ClearTerminal clears the terminal screen
func (r *Renderer) ClearTerminal() error {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	return cmd.Run()
}

// KeyEvent represents a keyboard event
type KeyEvent struct {
	Key uint32
}

// MouseEvent represents a mouse event
type MouseEvent struct {
	Position struct{ X, Y int32 }
	Button   uint8
	Pressed  bool
}