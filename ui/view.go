package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View renders the application's UI.
func (m Model) View() string {
	if m.Width == 0 || m.Height == 0 {
		return "Initializing..."
	}

	if m.IsSearching {
		header := lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor).MarginBottom(1).Render("VHTUI - Search using fzf")
		helpText := lipgloss.NewStyle().Foreground(SubtextColor).Padding(1, 1).Render("enter:search | esc:cancel")
		content := lipgloss.JoinVertical(lipgloss.Left, header, m.SearchInput.View(), helpText)
		return AppStyle.Copy().Padding(1, 1).Render(content)
	}

	if m.CreatingNewItem {
		header := lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor).MarginBottom(1).Render("VHTUI - Create New Item (relative to current path)")
		helpText := lipgloss.NewStyle().Foreground(SubtextColor).Padding(1, 1).Render("enter:create | esc:cancel")
		content := lipgloss.JoinVertical(lipgloss.Left, header, m.NewItemInput.View(), helpText)
		return AppStyle.Copy().Padding(1, 1).Render(content)
	}

	if m.ShowingSearchResults {
		return AppStyle.Copy().Padding(1, 1).Render(m.SearchResults.View())
	}

	if m.State == StateProjectMenu {
		header := lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor).MarginBottom(1).Render("VHTUI - Select or Create Project (TAB to switch)")
		helpText := lipgloss.NewStyle().Foreground(SubtextColor).Padding(1, 1).Render("↑/↓:nav | enter:select | /:search/create (fzf) | tab:switch panel | q:quit")
		
		recentStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(BorderColor)
		browserStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(BorderColor)
		
		if m.ActiveMenu == "recent" {
			recentStyle = recentStyle.BorderForeground(PrimaryColor)
		} else {
			browserStyle = browserStyle.BorderForeground(PrimaryColor)
		}

		recentView := recentStyle.Width(m.Width-4).Render(m.ProjectList.View())
		browserView := browserStyle.Width(m.Width-4).Render(m.FilePicker.View())

		content := lipgloss.JoinVertical(lipgloss.Left,
			header,
			recentView,
			browserView,
			helpText,
		)
		return AppStyle.Copy().Padding(1, 1).Render(content)
	}

	if m.State == StateAllFiles {
		listStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(PrimaryColor).Width(m.Width/3 - 2).Height(m.Height - 4)
		previewStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(BorderColor).Width(m.Width*2/3 - 2).Height(m.Height - 4)

		content := lipgloss.JoinHorizontal(lipgloss.Top,
			listStyle.Render(m.AllFilesList.View()),
			previewStyle.Render(m.FileView.View()),
		)
		
		var helpText string
		if m.ConfirmingDelete {
			helpText = lipgloss.NewStyle().Foreground(ErrorColor).Bold(true).Padding(0, 1).Render("Are you sure you want to permanently delete this file? (y/n)")
		} else if m.RenamingFile {
			helpText = lipgloss.NewStyle().Foreground(PrimaryColor).Bold(true).Padding(0, 1).Render("Rename to: " + m.RenameInput.View() + " (esc to cancel)")
		} else {
			helpText = lipgloss.NewStyle().Foreground(SubtextColor).Padding(0, 1).Render("↑/↓:nav | e:edit | m:set top | t:toggle role | d:delete | r:rename | a/esc/b:back")
		}
		
		return AppStyle.Copy().Padding(1, 1).Render(lipgloss.JoinVertical(lipgloss.Left, content, helpText))
	}
	
	if m.State == StateAddFile {
		header := lipgloss.NewStyle().Bold(true).Foreground(PrimaryColor).MarginBottom(1).Render("VHTUI - Select File to Add or press / to use fzf")
		content := lipgloss.JoinVertical(lipgloss.Left, header, m.AddFilePicker.View())
		return AppStyle.Copy().Padding(1, 1).Render(content)
	}

	legendLines := 1
	if m.ShowHelp {
		legendLines = 9
	}
	availableHeight := m.Height - legendLines // dynamic legend size
	if availableHeight < 10 {
		availableHeight = 10
	}

	sidebarWidth := m.Width / 3
	mainWidth := m.Width - sidebarWidth
	
	var mainHeight, bottomHeight int
	if m.MaximizeBottom {
		mainHeight = 0
		bottomHeight = availableHeight
	} else {
		mainHeight = availableHeight * 2 / 3
		bottomHeight = availableHeight - mainHeight
	}

	// Adjust styles based on active pane
	sidebarBorder := BorderColor
	mainBorder := BorderColor
	bottomBorder := BorderColor

	if m.ActivePane == PaneSidebar {
		sidebarBorder = PrimaryColor
	} else if m.ActivePane == PaneMain {
		mainBorder = PrimaryColor
	} else if m.ActivePane == PaneBottom {
		bottomBorder = PrimaryColor
	}

	// Render Sidebar
	sidebar := SidebarStyle.Copy().
		Width(sidebarWidth - 2). // -2 for borders
		Height(availableHeight - 2).
		BorderForeground(sidebarBorder).
		Render(m.FileList.View())

	// Render Main Panel
	var mainPanel string
	if !m.MaximizeBottom {
		mainTabs := m.renderMainTabs()
		mainContent := "Select a file to preview."
		if m.ActiveMain == MainTabFile {
			mainContent = m.FileView.View()
		} else {
			mainContent = m.DepsView.View()
		}

		mainPanel = MainPanelStyle.Copy().
			Width(mainWidth - 2).
			Height(mainHeight - 2).
			BorderForeground(mainBorder).
			Render(lipgloss.JoinVertical(lipgloss.Left, mainTabs, mainContent))
	}

	// Render Bottom Panel
	bottomTabs := m.renderBottomTabs()
	bottomContent := "Logs will appear here."
	if m.ActiveBottom == BottomTabLog {
		bottomContent = m.LogView.View()
	} else {
		bottomContent = m.renderProblems()
	}

	bottomPanel := BottomPanelStyle.Copy().
		Width(mainWidth - 2).
		Height(bottomHeight - 2).
		BorderForeground(bottomBorder).
		Render(lipgloss.JoinVertical(lipgloss.Left, bottomTabs, bottomContent))

	// Join right panels
	var rightPanels string
	if m.MaximizeBottom {
		rightPanels = bottomPanel
	} else {
		rightPanels = lipgloss.JoinVertical(lipgloss.Left, mainPanel, bottomPanel)
	}

	// Join all panels
	layout := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, rightPanels)

	// Help legend
	var helpText string
	if m.ShowHelp {
		helpText = lipgloss.NewStyle().Foreground(PrimaryColor).Padding(0, 1).Render(
			"HELP MENU (? to close)\n" +
			"------------------------\n" +
			"↑/↓: Navigate        | Enter/Right: Expand/Collapse\n" +
			"tab: Switch Pane     | 1/2: Switch Top Tabs\n" +
			"e: Edit file (nvim)  | n: Create new file\n" +
			"t: Toggle file role  | m: Set as Top Module\n" +
			"s: Run Simulation    | c: Generate Circuit\n" +
			"f: Maximize Logs     | l/p: Switch Log/Problems\n" +
			"b: Project Menu      | a: All Files | q: Quit",
		)
	} else if m.CreatingFile {
		helpText = lipgloss.NewStyle().Foreground(PrimaryColor).Padding(0, 1).Render("Enter new filename: " + m.NewFileInput.View() + " (esc to cancel)")
	} else {
		helpText = lipgloss.NewStyle().Foreground(SubtextColor).Padding(0, 1).Render("↑/↓:nav | enter:expand | tab:pane | a:all files | b:project | ?:help | q:quit")
	}

	return AppStyle.Render(lipgloss.JoinVertical(lipgloss.Left, layout, helpText))
}

func (m Model) renderMainTabs() string {
	fileTab := TabStyle.Render("1. File Preview")
	depsTab := TabStyle.Render("2. Dependency Graph")

	if m.ActiveMain == MainTabFile {
		fileTab = ActiveTabStyle.Render("1. File Preview")
	} else {
		depsTab = ActiveTabStyle.Render("2. Dependency Graph")
	}

	return TabContainerStyle.Render(lipgloss.JoinHorizontal(lipgloss.Left, fileTab, depsTab))
}

func (m Model) renderBottomTabs() string {
	logTab := TabStyle.Render("1. Log")
	probsTab := TabStyle.Render("2. Problems")

	if m.ActiveBottom == BottomTabLog {
		logTab = ActiveTabStyle.Render("1. Log")
	} else {
		probsTab = ActiveTabStyle.Render("2. Problems")
	}

	return TabContainerStyle.Render(lipgloss.JoinHorizontal(lipgloss.Left, logTab, probsTab))
}

func (m Model) renderProblems() string {
	if len(m.LinterErrors) == 0 {
		return lipgloss.NewStyle().Foreground(PrimaryColor).Render("No syntax errors. Looking good!")
	}
	
	var sb strings.Builder
	for _, err := range m.LinterErrors {
		sb.WriteString(fmt.Sprintf("• %s\n", err))
	}
	return lipgloss.NewStyle().Foreground(ErrorColor).Render(sb.String())
}
