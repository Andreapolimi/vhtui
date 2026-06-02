package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/filepicker"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

// Pane identifies which section of the app currently has focus.
type Pane int

const (
	PaneSidebar Pane = iota
	PaneMain
	PaneBottom
)

// MainTab identifies the active tab in the main panel.
type MainTab int

const (
	MainTabFile MainTab = iota
	MainTabDependencies
)

// BottomTab identifies the active tab in the bottom panel.
type BottomTab int

const (
	BottomTabLog BottomTab = iota
	BottomTabProblems
)

type AppState int

const (
	StateProjectMenu AppState = iota
	StateMainApp
	StateAllFiles
)

// editorFinishedMsg is sent when the external editor closes.
type editorFinishedMsg struct {
	err error
}

// Config is defined in config.go

// Model represents the application state.
type Model struct {
	State        AppState
	ProjectList  list.Model
	FilePicker   filepicker.Model
	ActiveMenu   string // "recent" or "browser"
	ProjectInput textinput.Model
	ExpandedNodes map[string]bool
	ShowHelp      bool

	// UI Components
	FileList     list.Model
	AllFilesList list.Model
	LogView      viewport.Model
	FileView   viewport.Model
	DepsView   viewport.Model

	// State
	ActivePane Pane
	ActiveMain MainTab
	ActiveBottom BottomTab

	Files        []string
	LinterErrors []string
	Config       Config
	IsCompiling  bool
	LogBuffer    string
	MaximizeBottom bool
	CreatingFile   bool
	NewFileInput   textinput.Model

	// Window dimensions
	Width  int
	Height int
}

// NewModel initializes the application model.
func NewModel(initialPath string) Model {
	gCfg := LoadGlobalConfig()
	var projItems []list.Item
	for _, p := range gCfg.RecentProjects {
		projItems = append(projItems, projectItem{path: p})
	}
	pl := list.New(projItems, list.NewDefaultDelegate(), 0, 0)
	pl.Title = "Recent Projects"
	pl.SetShowHelp(false)

	pi := textinput.New()
	pi.Placeholder = "Enter project absolute or relative path"
	pi.Width = 50
	pi.Focus()

	// Initialize the file list empty
	l := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	l.Title = "VHDL Modules"
	l.SetShowHelp(false)

	al := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	al.Title = "All Files (Flat) - 'm' Set Top | 't' Toggle Role | 'esc'/'b'/'a' Back"
	al.SetShowHelp(false)

	// Initialize viewports
	lv := viewport.New(0, 0)
	fv := viewport.New(0, 0)
	dv := viewport.New(0, 0)

	ti := textinput.New()
	ti.Placeholder = "module.vhd"
	ti.CharLimit = 156
	ti.Width = 30

	fp := filepicker.New()
	fp.DirAllowed = true
	fp.FileAllowed = false
	fp.ShowHidden = true
	fp.CurrentDirectory, _ = os.Getwd()

	// Initial empty content handled in State change

	m := Model{
		State:        StateProjectMenu,
		ProjectList:  pl,
		FilePicker:   fp,
		ActiveMenu:   "browser",
		ProjectInput: pi,
		FileList:     l,
		AllFilesList: al,
		LogView:      lv,
		FileView:    fv,
		DepsView:    dv,
		ActivePane:  PaneSidebar,
		ActiveMain:  MainTabFile,
		ActiveBottom: BottomTabLog,
		NewFileInput: ti,
		ExpandedNodes: make(map[string]bool),
	}

	if initialPath != "" {
		abs, _ := filepath.Abs(initialPath)
		os.MkdirAll(abs, 0755)
		os.Chdir(abs)
		AddRecentProject(abs)
		
		cfg, _ := InitEnvironment()
		m.Config = cfg
		m.FileList.SetItems(getVHDLFilesTree(".", cfg, m.ExpandedNodes))
		m.State = StateMainApp
	}

	return m
}

// Init initializes the Bubble Tea application.
func (m Model) Init() tea.Cmd {
	if m.State == StateProjectMenu {
		return m.FilePicker.Init()
	}
	if i, ok := m.FileList.SelectedItem().(fileItem); ok {
		return lintFileCmd(i.path)
	}
	return nil
}

// Update handles messages and updates the model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	if m.State == StateProjectMenu {
		switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.Width = msg.Width
			m.Height = msg.Height
			m.ProjectList.SetSize(m.Width-6, (m.Height-8)/2)
			m.FilePicker.Height = (m.Height-8)/2
			return m, nil
		case tea.KeyMsg:
			if msg.String() == "ctrl+c" || msg.String() == "q" {
				return m, tea.Quit
			}
			if msg.String() == "tab" {
				if m.ActiveMenu == "recent" {
					m.ActiveMenu = "browser"
				} else {
					m.ActiveMenu = "recent"
				}
				return m, nil
			}

			if m.ActiveMenu == "recent" && msg.String() == "enter" {
				if i, ok := m.ProjectList.SelectedItem().(projectItem); ok {
					path := i.path
					os.MkdirAll(path, 0755)
					os.Chdir(path)
					AddRecentProject(path)
					
					cfg, _ := InitEnvironment()
					m.Config = cfg
					
					items := getVHDLFilesTree(".", cfg, m.ExpandedNodes)
					m.FileList.SetItems(items)
					if len(items) > 0 {
						if fi, ok := items[0].(fileItem); ok {
							m.FileView.SetContent(readFileContent(fi.path))
							m.DepsView.SetContent(analyzeDependencies(fi.path))
							cmds = append(cmds, lintFileCmd(fi.path))
						}
					}
					
					m.State = StateMainApp
					return m, tea.Batch(append(cmds, func() tea.Msg { return tea.WindowSizeMsg{Width: m.Width, Height: m.Height} })...)
				}
			}
		}
		
		var cmd tea.Cmd
		if m.ActiveMenu == "browser" {
			m.FilePicker, cmd = m.FilePicker.Update(msg)
			if didSelect, path := m.FilePicker.DidSelectFile(msg); didSelect {
				os.Chdir(path)
				AddRecentProject(path)
				
				cfg, _ := InitEnvironment()
				m.Config = cfg
				items := getVHDLFilesTree(".", cfg, m.ExpandedNodes)
				m.FileList.SetItems(items)
				if len(items) > 0 {
					if fi, ok := items[0].(fileItem); ok {
						m.FileView.SetContent(readFileContent(fi.path))
						m.DepsView.SetContent(analyzeDependencies(fi.path))
						cmds = append(cmds, lintFileCmd(fi.path))
					}
				}
				m.State = StateMainApp
				return m, tea.Batch(append(cmds, func() tea.Msg { return tea.WindowSizeMsg{Width: m.Width, Height: m.Height} })...)
			}
		} else {
			m.ProjectList, cmd = m.ProjectList.Update(msg)
		}
		return m, cmd
	}

	if m.State == StateAllFiles {
		switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.Width = msg.Width
			m.Height = msg.Height
			m.AllFilesList.SetSize(m.Width-8, m.Height-4)
			return m, nil
		case tea.KeyMsg:
			switch msg.String() {
			case "esc", "a", "q", "ctrl+c", "b":
				m.State = StateMainApp
				m.FileList.SetItems(getVHDLFilesTree(".", m.Config, m.ExpandedNodes))
				return m, func() tea.Msg { return tea.WindowSizeMsg{Width: m.Width, Height: m.Height} }
			case "t":
				if i, ok := m.AllFilesList.SelectedItem().(fileItem); ok {
					switch i.role {
					case "source": i.role = "testbench"
					case "testbench": i.role = "disabled"
					case "disabled": i.role = "source"
					}
					m.Config.Files[i.title] = i.role
					SaveConfig(m.Config)
					m.AllFilesList.SetItems(getFlatVHDLFiles(".", m.Config))
				}
			case "m":
				if i, ok := m.AllFilesList.SelectedItem().(fileItem); ok {
					if i.role == "testbench" {
						m.Config.TopTestbench = i.path
					} else {
						m.Config.TopSource = i.path
					}
					SaveConfig(m.Config)
					m.AllFilesList.SetItems(getFlatVHDLFiles(".", m.Config))
				}
			}
		}
		var cmd tea.Cmd
		m.AllFilesList, cmd = m.AllFilesList.Update(msg)
		return m, cmd
	}

	if m.CreatingFile {
		switch msg := msg.(type) {
		case tea.KeyMsg:
			switch msg.String() {
			case "esc":
				m.CreatingFile = false
				m.NewFileInput.Blur()
				return m, nil
			case "enter":
				filename := m.NewFileInput.Value()
				if filename != "" {
					if !strings.HasSuffix(filename, ".vhd") {
						filename += ".vhd"
					}
					os.WriteFile(filename, []byte("library IEEE;\nuse IEEE.STD_LOGIC_1164.ALL;\n\n"), 0644)
					items := getVHDLFilesTree(".", m.Config, m.ExpandedNodes)
					m.FileList.SetItems(items)
					m.CreatingFile = false
					m.NewFileInput.Blur()
					
					editor := os.Getenv("EDITOR")
					if editor == "" { editor = "nvim" }
					c := exec.Command(editor, filename)
					return m, tea.ExecProcess(c, func(err error) tea.Msg {
						return editorFinishedMsg{err}
					})
				}
			}
		}
		
		var cmd tea.Cmd
		m.NewFileInput, cmd = m.NewFileInput.Update(msg)
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		
		// Recalculate dimensions for components
		availableHeight := m.Height - 1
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
		
		// Sidebar list dimensions
		m.FileList.SetSize(sidebarWidth-2, availableHeight-2)
		
		// Viewport dimensions
		m.LogView.Width = mainWidth - 2
		m.LogView.Height = bottomHeight - 4
		
		if mainHeight > 4 {
			m.FileView.Width = mainWidth - 2
			m.FileView.Height = mainHeight - 4
			
			m.DepsView.Width = mainWidth - 2
			m.DepsView.Height = mainHeight - 4
		}

	case lintFinishedMsg:
		m.LinterErrors = msg.errors

	case editorFinishedMsg:
		if i, ok := m.FileList.SelectedItem().(fileItem); ok {
			m.FileView.SetContent(readFileContent(i.path))
			m.DepsView.SetContent(analyzeDependencies(i.path))
			cmds = append(cmds, lintFileCmd(i.path))
		}

	case logStreamMsg:
		if m.LogBuffer != "" {
			m.LogBuffer += "\n"
		}
		m.LogBuffer += msg.line
		m.LogView.SetContent(m.LogBuffer)
		m.LogView.GotoBottom()
		if msg.next != nil {
			cmds = append(cmds, msg.next)
		}

	case taskFinishedMsg:
		m.IsCompiling = false
		if msg.success {
			cmds = append(cmds, launchSurfer(msg.module))
		}

	case tea.KeyMsg:
		if m.IsCompiling && msg.String() != "ctrl+c" && msg.String() != "q" {
			// Ignore other inputs while compiling
			return m, nil
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "b":
			m.State = StateProjectMenu
			return m, nil
		case "a":
			m.State = StateAllFiles
			m.AllFilesList.SetSize(m.Width-8, m.Height-4)
			m.AllFilesList.SetItems(getFlatVHDLFiles(".", m.Config))
			return m, nil
		case "?":
			m.ShowHelp = !m.ShowHelp
			return m, nil
		case "right":
			if i, ok := m.FileList.SelectedItem().(fileItem); ok && i.hasChildren {
				m.ExpandedNodes[i.path] = true
				m.FileList.SetItems(getVHDLFilesTree(".", m.Config, m.ExpandedNodes))
			}
		case "left":
			if i, ok := m.FileList.SelectedItem().(fileItem); ok && i.hasChildren {
				m.ExpandedNodes[i.path] = false
				m.FileList.SetItems(getVHDLFilesTree(".", m.Config, m.ExpandedNodes))
			}
		case "enter":
			if i, ok := m.FileList.SelectedItem().(fileItem); ok && i.hasChildren {
				m.ExpandedNodes[i.path] = !m.ExpandedNodes[i.path]
				m.FileList.SetItems(getVHDLFilesTree(".", m.Config, m.ExpandedNodes))
			}
		case "f":
			m.MaximizeBottom = !m.MaximizeBottom
			return m, func() tea.Msg { return tea.WindowSizeMsg{Width: m.Width, Height: m.Height} }
		case "n":
			if !m.IsCompiling {
				m.CreatingFile = true
				m.NewFileInput.Focus()
				m.NewFileInput.SetValue("")
				return m, textinput.Blink
			}
		case "t":
			if i, ok := m.FileList.SelectedItem().(fileItem); ok {
				switch i.role {
				case "source": i.role = "testbench"
				case "testbench": i.role = "disabled"
				case "disabled": i.role = "source"
				}
				m.Config.Files[i.title] = i.role
				SaveConfig(m.Config)
				
				items := getVHDLFilesTree(".", m.Config, m.ExpandedNodes)
				m.FileList.SetItems(items)
			}
		case "m":
			if i, ok := m.FileList.SelectedItem().(fileItem); ok {
				if i.role == "testbench" {
					m.Config.TopTestbench = i.path
				} else {
					m.Config.TopSource = i.path
				}
				SaveConfig(m.Config)
				m.FileList.SetItems(getVHDLFilesTree(".", m.Config, m.ExpandedNodes))
			}
		case "e":
			// Edit the selected file
			if i, ok := m.FileList.SelectedItem().(fileItem); ok {
				editor := os.Getenv("EDITOR")
				if editor == "" {
					editor = "nvim"
				}
				c := exec.Command(editor, i.path)
				return m, tea.ExecProcess(c, func(err error) tea.Msg {
					return editorFinishedMsg{err}
				})
			}
		case "s":
			if !m.IsCompiling {
				if m.Config.TopTestbench == "" {
					m.LogBuffer = "Error: No Top Testbench selected. Press 'a' to view all files and 'm' to set one."
					m.LogView.SetContent(m.LogBuffer)
					m.ActivePane = PaneBottom
					m.ActiveBottom = BottomTabLog
					return m, nil
				}
				m.IsCompiling = true
				m.LogBuffer = ""
				m.LogView.SetContent("")
				m.ActivePane = PaneBottom
				m.ActiveBottom = BottomTabLog
				cmds = append(cmds, runSimulation(m.Config.TopTestbench, getTreeFiles(".", m.Config, m.Config.TopTestbench)))
			}
		case "c":
			if !m.IsCompiling {
				if m.Config.TopSource == "" {
					m.LogBuffer = "Error: No Top Source selected. Press 'a' to view all files and 'm' to set one."
					m.LogView.SetContent(m.LogBuffer)
					m.ActivePane = PaneBottom
					m.ActiveBottom = BottomTabLog
					return m, nil
				}
				m.IsCompiling = true
				m.LogBuffer = ""
				m.LogView.SetContent("")
				m.ActivePane = PaneBottom
				m.ActiveBottom = BottomTabLog
				cmds = append(cmds, runCircuitGeneration(m.Config.TopSource, getTreeFiles(".", m.Config, m.Config.TopSource)))
			}
		case "tab":
			// Cycle active pane
			m.ActivePane = (m.ActivePane + 1) % 3
		case "1", "2":
			// Switch tabs within the active pane
			if m.ActivePane == PaneMain {
				if msg.String() == "1" {
					m.ActiveMain = MainTabFile
				} else {
					m.ActiveMain = MainTabDependencies
				}
			} else if m.ActivePane == PaneBottom {
				if msg.String() == "1" {
					m.ActiveBottom = BottomTabLog
				} else {
					m.ActiveBottom = BottomTabProblems
				}
			}
		}
	}

	// Route messages to the active component
	switch m.ActivePane {
	case PaneSidebar:
		prevIndex := m.FileList.Index()
		m.FileList, cmd = m.FileList.Update(msg)
		cmds = append(cmds, cmd)

		// If selection changed, update the file preview
		if m.FileList.Index() != prevIndex {
			if i, ok := m.FileList.SelectedItem().(fileItem); ok {
				m.FileView.SetContent(readFileContent(i.path))
				m.FileView.GotoTop() // Reset viewport scroll
				m.DepsView.SetContent(analyzeDependencies(i.path))
				m.DepsView.GotoTop()
				cmds = append(cmds, lintFileCmd(i.path))
			}
		}
	case PaneMain:
		if m.ActiveMain == MainTabFile {
			m.FileView, cmd = m.FileView.Update(msg)
			cmds = append(cmds, cmd)
		} else if m.ActiveMain == MainTabDependencies {
			m.DepsView, cmd = m.DepsView.Update(msg)
			cmds = append(cmds, cmd)
		}
	case PaneBottom:
		if m.ActiveBottom == BottomTabLog {
			m.LogView, cmd = m.LogView.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}
