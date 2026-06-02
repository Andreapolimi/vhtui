package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Base Colors
	PrimaryColor   = lipgloss.Color("#7D56F4")
	SecondaryColor = lipgloss.Color("#F25D94")
	TextColor      = lipgloss.Color("#FAFAFA")
	SubtextColor   = lipgloss.Color("#A0A0A0")
	BorderColor    = lipgloss.Color("#3C3C3C")
	HighlightColor = lipgloss.Color("#2E2E2E")
	ErrorColor     = lipgloss.Color("#E03131")

	// Global Styles
	AppStyle = lipgloss.NewStyle().Padding(0, 0)

	// Layout Styles
	SidebarStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(BorderColor)

	MainPanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(BorderColor)

	BottomPanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(BorderColor)

	// Tab Styles
	TabStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(SubtextColor)

	ActiveTabStyle = TabStyle.
			Foreground(PrimaryColor).
			Bold(true).
			Underline(true)

	TabContainerStyle = lipgloss.NewStyle().
				MarginBottom(1)
)
