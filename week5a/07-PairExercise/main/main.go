// The main program tests both the geo and weather packages.
// It uses the bubbletea package as a modern TUI.
package main

import (
	"05a-ReflectionFunctions/week5a/07-PairExercise/geo-facade"
	"05a-ReflectionFunctions/week5a/07-PairExercise/weather-facade"
	"fmt"
	"log"
	"os"

	"github.com/YOUR-USERNAME/geo-facade"
	"github.com/YOUR_USERNAME/weather-facade"
	tea "github.com/charmbracelet/bubbletea"
)

type model struct {
	choices  []geo.Location
	cursor   int
	selected int
	temp     float64
	err      error
}

func initialModel() model {
	// US locations, last one is invalid
	zips := []string{
		"14623", "90210", "10001", "33139", "60601",
		"94102", "02108", "98101", "80202", "85001",
		"00000",
	}

	var locations []geo.Location

	fmt.Println("Fetching location data... please wait.")

	for _, z := range zips {
		// get location from Student A (geo)
		loc, err := geo.GetCoords(z)
		if err != nil {
			// handle the invalid zip case (like 00000)
			locations = append(locations, geo.Location{
				Zip:      z,
				City:     "INVALID ZIP",
				Latitude: 999.9, // this triggers the weather error logic
			})
		} else {
			locations = append(locations, loc)
		}
	}

	return model{
		choices:  locations,
		selected: -1,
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
			m.selected = m.cursor
			loc := m.choices[m.selected]

			// pass Student A's data (geo) to Student B's function (weather)
			t, err := weather.GetTemp(loc.Latitude, loc.Longitude)
			m.temp = t
			m.err = err
		}
	}
	return m, nil
}

func (m model) View() string {
	s := "--- US WEATHER DASHBOARD ---\n"
	s += "Select a city (Arrows to move, Space/Enter to select, Q to quit):\n\n"

	for i, choice := range m.choices {
		cursor := " "
		if m.cursor == i {
			cursor = ">"
		}
		// use validated Zip field from Student A (geo)
		s += fmt.Sprintf("%s [%5s] %-18s (Lat: %7.2f)\n", cursor, choice.Zip, choice.City, choice.Latitude)
	}

	if m.selected != -1 {
		s += "\n----------------------------\n"
		selectedCity := m.choices[m.selected].City
		if m.err != nil {
			s += fmt.Sprintf("❌ Error fetching weather for %s: %v\n", selectedCity, m.err)
		} else {
			s += fmt.Sprintf("✅ Current Temperature in %s: %.1f°C\n", selectedCity, m.temp)
		}
		s += "----------------------------\n"
	}

	return s
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		log.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
