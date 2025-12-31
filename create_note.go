package main

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type createNotePane struct {
	textInput textinput.Model
}

func newCreateNotePane() createNotePane {
	ti := textinput.New()
	ti.Placeholder = "Enter a note name"
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 20

	return createNotePane{textInput: ti}
}

func (m *createNotePane) Update(msg tea.Msg, base *baseState) (done bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			base.notes = append(base.notes, note{
				name:     m.textInput.Value(),
				location: "in memory",
			})
			return true
		}
	}
	ti, _ := m.textInput.Update(msg)
	m.textInput = ti
	return false
}

func (m *createNotePane) View() string { return m.textInput.View() }
