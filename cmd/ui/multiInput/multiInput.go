// Package multiInput provides functions that
// help define and draw a multi-input step
package multiInput

import (
	"fmt"

	"github.com/melkeydev/go-blueprint/cmd/program"
	"github.com/melkeydev/go-blueprint/cmd/steps"
	opentui "github.com/melkeydev/go-blueprint/cmd/ui"
)

var (
	focusedColor = opentui.NewRGB(0.004, 0.988, 0.773) // #01FAC6
	titleBgColor = opentui.NewRGB(0.004, 0.988, 0.773) // #01FAC6
	titleFgColor = opentui.NewRGB(0.012, 0.012, 0.012) // #030303
	descColor    = opentui.NewRGB(0.251, 0.741, 0.639) // #40BDA3
	textColor    = opentui.White
)

// A Selection represents a choice made in a multiInput step
type Selection struct {
	Choice string
}

// Update changes the value of a Selection's Choice
func (s *Selection) Update(value string) {
	s.Choice = value
}

// A multiInput.model contains the data for the multiInput step.
type model struct {
	cursor   int
	choices  []steps.Item
	selected map[int]struct{}
	choice   *Selection
	header   string
	exit     *bool
}

func (m model) Init() {
	// Initialize if needed
}

// InitialModelMulti initializes a multiInput step with
// the given data
func InitialModelMulti(choices []steps.Item, selection *Selection, header string, program *program.Project) model {
	return model{
		choices:  choices,
		selected: make(map[int]struct{}),
		choice:   selection,
		header:   header,
		exit:     &program.Exit,
	}
}

// Update is called when "things happen", it checks for
// important keystrokes to signal when to quit, change selection,
// and confirm the selection.
func (m model) Update(msg interface{}) (model, bool) {
	switch msg := msg.(type) {
	case opentui.KeyEvent:
		switch msg.Key {
		case 'q', 3: // Ctrl+C
			*m.exit = true
			return m, true // quit
		case 'k', 65: // Up arrow or 'k'
			if m.cursor > 0 {
				m.cursor--
			}
		case 'j', 66: // Down arrow or 'j'
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}
		case 13, 32: // Enter or Space
			if len(m.selected) == 1 {
				m.selected = make(map[int]struct{})
			}
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
			} else {
				m.selected[m.cursor] = struct{}{}
			}
		case 'y':
			if len(m.selected) == 1 {
				for selectedKey := range m.selected {
					m.choice.Update(m.choices[selectedKey].Title)
					m.cursor = selectedKey
				}
				return m, true // quit
			}
		}
	}
	return m, false
}

// View is called to draw the multiInput step
func (m model) View(renderer *opentui.Renderer) error {
	buffer, err := renderer.GetNextBuffer()
	if err != nil {
		return err
	}

	// Clear buffer
	if err := buffer.Clear(opentui.Black); err != nil {
		return err
	}

	y := uint32(0)

	// Draw header with background
	headerWidth := uint32(len(m.header))
	if err := buffer.FillRect(0, y, headerWidth+2, 1, titleBgColor); err != nil {
		return err
	}
	if err := buffer.DrawText(m.header, 1, y, titleFgColor, nil, 0); err != nil {
		return err
	}
	y += 2

	// Draw choices
	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		checked := " "
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		// Draw cursor and checkbox
		line := fmt.Sprintf("%s [%s] %s", cursor, checked, choice.Title)
		if m.cursor == i {
			if err := buffer.DrawText(line, 0, y, focusedColor, nil, opentui.AttrBold); err != nil {
				return err
			}
		} else {
			if err := buffer.DrawText(line, 0, y, textColor, nil, 0); err != nil {
				return err
			}
		}
		y++

		// Draw description
		if choice.Desc != "" {
			desc := "    " + choice.Desc
			if err := buffer.DrawText(desc, 0, y, descColor, nil, 0); err != nil {
				return err
			}
			y++
		}
		y++ // Extra space between items
	}

	// Draw confirmation message
	confirmMsg := "Press y to confirm choice."
	if err := buffer.DrawText(confirmMsg, 0, y, focusedColor, nil, opentui.AttrBold); err != nil {
		return err
	}

	return renderer.Render(false)
}