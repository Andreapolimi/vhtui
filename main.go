package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"vhtui/ui"
)

func main() {
	var initialPath string
	if len(os.Args) > 1 {
		initialPath = os.Args[1]
	}

	p := tea.NewProgram(ui.NewModel(initialPath), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
