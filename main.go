package main

import (
	"fmt"
	"log"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var baseStyle = lipgloss.NewStyle().
	BorderStyle(lipgloss.NormalBorder()).
	BorderForeground(lipgloss.Color("240"))

type (
	note struct {
		name     string
		location string
	}

	baseState struct {
		notes  []note
		cursor int
	}

	model struct {
		baseState
		table table.Model
		pane  cmdPane
	}
	cmdPane interface {
		Update(msg tea.Msg, m *baseState) (done bool)
		View() string
	}
)

func initialModel(notes []note) model {
	rows := notesToRows(notes)
	cols := []table.Column{
		{
			Title: "Name", Width: 50,
		},
		{
			Title: "Location", Width: 50,
		},
	}
	t := table.New(table.WithColumns(cols),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(7),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)
	return model{
		table: t,
		baseState: baseState{
			notes: notes,
		},
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.pane != nil {
		if done := m.pane.Update(msg, &m.baseState); done {
			m.pane = nil
		}
		rows := notesToRows(m.notes)
		m.table.SetRows(rows)
	} else {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case tea.KeyCtrlC.String(), "q":
				return m, tea.Quit
			case "n":
				model := newCreateNotePane()
				m.pane = &model
			default:
				m.table, cmd = m.table.Update(msg)
			}
		}
	}
	return m, cmd
}

func (m model) Init() tea.Cmd { return nil }
func (m model) View() string {
	s := "notes\n\n"
	s += baseStyle.Render(m.table.View())
	s += fmt.Sprintln()
	if m.pane != nil {
		s += baseStyle.Render(m.pane.View())
	}
	return s
}
func notesToRows(notes []note) []table.Row {
	rows := []table.Row{}
	for _, v := range notes {
		rows = append(rows, table.Row{v.name, v.location})
	}
	return rows
}
func main() {
	n := []note{
		{
			name:     "note1",
			location: "in memory",
		},
		{
			name:     "note2",
			location: "in memory",
		},
	}
	p := tea.NewProgram(initialModel(n))
	if _, err := p.Run(); err != nil {
		log.Fatalf("Alas, there's been an error: %v\n", err)
	}
}
