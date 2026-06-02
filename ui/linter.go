package ui

import (
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// lintFinishedMsg is sent when the background linter finishes.
type lintFinishedMsg struct {
	errors []string
}

// lintFileCmd returns a tea.Cmd that runs the linter asynchronously.
func lintFileCmd(path string) tea.Cmd {
	return func() tea.Msg {
		cmd := exec.Command("ghdl", "-s", path)
		out, err := cmd.CombinedOutput()
		
		var errors []string
		if err != nil {
			// Parse the output line by line
			lines := strings.Split(string(out), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line != "" {
					errors = append(errors, line)
				}
			}
		}
		
		return lintFinishedMsg{errors: errors}
	}
}
