// Package textinput provides functions that
// help define and draw a text-input step
package textinput

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/melkeydev/go-blueprint/cmd/program"
opentui "github.com/melkeydev/go-blueprint/cmd/ui"
)

var (
	titleStyle = opentui.NewRGB(0.004, 0.988, 0.773) // #01FAC6
	errorStyle = opentui.NewRGB(1.0, 0.529, 0.0)      // #FF8700
	textStyle  = opentui.White
)

// Output represents the text provided in a textinput step
type Output struct {
	Output string
}

// Output.update updates the value of the Output
func (o *Output) update(val string) {
	o.Output = val
}

// A textinput.model contains the data for the textinput step.
type model struct {
	text       string
	cursorPos  int
	err        error
	output     *Output
	header     string
	exit       *bool
	width      int
	charLimit  int
	focused    bool
}

// sanitizeInput verifies that an input text string gets validated
func sanitizeInput(input string) error {
	matched, err := regexp.MatchString("^[a-zA-Z0-9_\\/.-]+$", input)
	if !matched {
		return fmt.Errorf("string violates the input regex pattern, err: %v", err)
	}
	return nil
}

// InitialTextInputModel initializes a textinput step
// with the given data
func InitialTextInputModel(output *Output, header string, program *program.Project) model {
	return model{
		text:      "",
		cursorPos: 0,
		err:       nil,
		output:    output,
		header:    header,
		exit:      &program.Exit,
		width:     20,
		charLimit: 156,
		focused:   true,
	}
}

// CreateErrorInputModel creates a textinput step
// with the given error
func CreateErrorInputModel(err error) model {
	exit := true
	return model{
		text:      "",
		cursorPos: 0,
		err:       errors.New(err.Error()),
		output:    nil,
		header:    "",
		exit:      &exit,
		width:     20,
		charLimit: 156,
		focused:   false,
	}
}

// Init is called at the beginning of a textinput step
func (m model) Init() {
	// Initialize the renderer if needed
}

// Update is called when "things happen", it checks for the users text input,
// and for Ctrl+C or Esc to close the program.
func (m model) Update(msg interface{}) (model, bool) {
	switch msg := msg.(type) {
	case opentui.KeyEvent:
		switch msg.Key {
		case 13: // Enter
			if len(m.text) > 1 {
				if err := sanitizeInput(m.text); err != nil {
					m.err = err
					return m, false
				}
				m.output.update(m.text)
				return m, true // quit
			}
		case 27: // Escape
			*m.exit = true
			return m, true // quit
		case 8, 127: // Backspace/Delete
			if m.cursorPos > 0 {
				m.text = m.text[:m.cursorPos-1] + m.text[m.cursorPos:]
				m.cursorPos--
			}
		default:
			// Regular character input
			if msg.Key >= 32 && msg.Key <= 126 && len(m.text) < m.charLimit {
				char := string(rune(msg.Key))
				m.text = m.text[:m.cursorPos] + char + m.text[m.cursorPos:]
				m.cursorPos++
			}
		}
	}
	return m, false
}

// View is called to draw the textinput step
func (m model) View(renderer *opentui.Renderer) error {
	buffer, err := renderer.GetNextBuffer()
	if err != nil {
		return err
	}

	// Clear buffer
	if err := buffer.Clear(opentui.Black); err != nil {
		return err
	}

	// Draw header
	if err := buffer.DrawText(m.header, 0, 0, titleStyle, nil, 0); err != nil {
		return err
	}

	// Draw input field
	inputY := uint32(2)
	fieldWidth := uint32(m.width)

	// Draw field background
	if err := buffer.FillRect(0, inputY, fieldWidth+2, 3, opentui.NewRGB(0.2, 0.2, 0.2)); err != nil {
		return err
	}

	// Draw field border
	if err := buffer.DrawText("┌"+strings.Repeat("─", int(fieldWidth))+"┐", 0, inputY, opentui.Gray, nil, 0); err != nil {
		return err
	}
	if err := buffer.DrawText("│", 0, inputY+1, opentui.Gray, nil, 0); err != nil {
		return err
	}
	if err := buffer.DrawText("│", fieldWidth+1, inputY+1, opentui.Gray, nil, 0); err != nil {
		return err
	}
	if err := buffer.DrawText("└"+strings.Repeat("─", int(fieldWidth))+"┘", 0, inputY+2, opentui.Gray, nil, 0); err != nil {
		return err
	}

	// Draw text content
	displayText := m.text
	if len(displayText) > int(fieldWidth) {
		start := len(displayText) - int(fieldWidth)
		displayText = displayText[start:]
	}

	if err := buffer.DrawText(displayText, 1, inputY+1, textStyle, nil, 0); err != nil {
		return err
	}

	// Draw cursor if focused
	if m.focused {
		cursorX := uint32(1 + m.cursorPos)
		if cursorX > fieldWidth {
			cursorX = fieldWidth
		}
		if err := buffer.DrawText("█", cursorX, inputY+1, opentui.White, nil, 0); err != nil {
			return err
		}
	}

	// Draw error if present
	if m.err != nil {
		if err := buffer.DrawText(m.err.Error(), 0, inputY+4, errorStyle, nil, 0); err != nil {
			return err
		}
	}

	return renderer.Render(false)
}

func (m model) Err() string {
	if m.err != nil {
		return m.err.Error()
	}
	return ""
}