package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	choices  []string
	cursor   int
	selected map[int]struct{} // A set to track checked items
	status   string           // Dynamic footer message
}

func initialModel() model {
	return model{
		choices:  []string{"Implement Interface", "Fix TTY Error", "Master Reflection", "Drink Coffee"},
		selected: make(map[int]struct{}),
		status:   "Use arrows to move, space to select, q to quit",
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.cursor < len(m.choices)-1 {
				m.cursor++
			}

		case "enter", " ":
			// Toggle selection
			_, ok := m.selected[m.cursor]
			if ok {
				delete(m.selected, m.cursor)
				m.status = fmt.Sprintf("Unchecked: %s", m.choices[m.cursor])
			} else {
				m.selected[m.cursor] = struct{}{}
				m.status = fmt.Sprintf("Completed: %s!", m.choices[m.cursor])
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	// The View is just a big string builder
	s := "--- GO LAB TASK MANAGER ---\n\n"

	for i, choice := range m.choices {
		// Is the cursor on this row?
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}

		// Is this item checked?
		checked := " "
		if _, ok := m.selected[i]; ok {
			checked = "x"
		}

		// Use Sprintf and append with +=
		s += fmt.Sprintf("%s [%s] %s\n", cursor, checked, choice)
	}

	// Add the dynamic footer
	s += fmt.Sprintf("\n--- %s ---\n", m.status)
	return s
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
