package ui

import (
	"fmt"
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
	StateAddFile
)

type fzfResultMsg struct {
	action  string
	result  string
	baseDir string
}

func runFzfCmd(action, prompt, sourceCmd, baseDir string) tea.Cmd {
	tmpFile := filepath.Join(os.TempDir(), "vhtui_fzf_out")
	cmdStr := fmt.Sprintf("%s | fzf --prompt='%s ' --print-query --bind 'enter:print-query+accept' > %s", sourceCmd, prompt, tmpFile)
	c := exec.Command("sh", "-c", cmdStr)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		out, _ := os.ReadFile(tmpFile)
		os.Remove(tmpFile)
		
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		var result string
		if len(lines) == 2 && lines[1] != "" {
			result = lines[1]
		} else if len(lines) > 0 && lines[0] != "" {
			result = lines[0]
		}
		
		return fzfResultMsg{action: action, result: result, baseDir: baseDir}
	})
}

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
	AddFilePicker filepicker.Model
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
	ConfirmingDelete bool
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

	afp := filepicker.New()
	afp.AllowedTypes = []string{".vhd"}
	afp.CurrentDirectory, _ = os.Getwd()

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
		AddFilePicker: afp,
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
			switch msg.String() {
			case "tab":
				if m.ActiveMenu == "recent" {
					m.ActiveMenu = "browser"
				} else {
					m.ActiveMenu = "recent"
				}
				return m, nil
			case "/":
				return m, runFzfCmd("open_project", "Search or Create Project> ", fmt.Sprintf("find %s -maxdepth 3 -type d 2>/dev/null", m.FilePicker.CurrentDirectory), m.FilePicker.CurrentDirectory)
			case "ctrl+c", "q":
				return m, tea.Quit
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
			if m.AllFilesList.FilterState() == list.Filtering {
				break
			}
			
			if m.ConfirmingDelete {
				switch msg.String() {
				case "y", "Y":
					if i, ok := m.AllFilesList.SelectedItem().(fileItem); ok {
						os.Remove(i.path)
						delete(m.Config.Files, i.title)
						SaveConfig(m.Config)
						m.AllFilesList.SetItems(getFlatVHDLFiles(".", m.Config))
						if fi, ok2 := m.AllFilesList.SelectedItem().(fileItem); ok2 {
							m.FileView.SetContent(readFileContent(fi.path))
						} else {
							m.FileView.SetContent("")
						}
					}
					m.ConfirmingDelete = false
				case "n", "N", "esc":
					m.ConfirmingDelete = false
				}
				return m, nil
			}

			switch msg.String() {
			case "esc", "a", "q", "ctrl+c", "b":
				m.State = StateMainApp
				m.FileList.SetItems(getVHDLFilesTree(".", m.Config, m.ExpandedNodes))
				return m, func() tea.Msg { return tea.WindowSizeMsg{Width: m.Width, Height: m.Height} }
			case "e":
				if i, ok := m.AllFilesList.SelectedItem().(fileItem); ok {
					editor := os.Getenv("EDITOR")
					if editor == "" { editor = "nvim" }
					c := exec.Command(editor, i.path)
					return m, tea.ExecProcess(c, func(err error) tea.Msg {
						return editorFinishedMsg{err}
					})
				}
			case "d":
				if _, ok := m.AllFilesList.SelectedItem().(fileItem); ok {
					m.ConfirmingDelete = true
				}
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
		
		if i, ok := m.AllFilesList.SelectedItem().(fileItem); ok {
			m.FileView.SetContent(readFileContent(i.path))
		} else {
			m.FileView.SetContent("")
		}
		
		return m, cmd
	}

	if m.State == StateAddFile {
		switch msg := msg.(type) {
		case tea.WindowSizeMsg:
			m.Width = msg.Width
			m.Height = msg.Height
			m.AddFilePicker.Height = m.Height - 4
			return m, nil
		case tea.KeyMsg:
			switch msg.String() {
			case "esc", "q", "ctrl+c":
				m.State = StateMainApp
				return m, nil
			case "/":
				return m, runFzfCmd("add_file", "Search or Create File> ", fmt.Sprintf("find %s -type f -name '*.vhd' 2>/dev/null", m.AddFilePicker.CurrentDirectory), m.AddFilePicker.CurrentDirectory)
			}
		}
		var cmd tea.Cmd
		m.AddFilePicker, cmd = m.AddFilePicker.Update(msg)
		if didSelect, path := m.AddFilePicker.DidSelectFile(msg); didSelect {
			targetName := filepath.Base(path)
			input, _ := os.ReadFile(path)
			os.WriteFile(targetName, input, 0644)
			m.FileList.SetItems(getVHDLFilesTree(".", m.Config, m.ExpandedNodes))
			m.State = StateMainApp
			return m, func() tea.Msg { return tea.WindowSizeMsg{Width: m.Width, Height: m.Height} }
		}
		return m, cmd
	}

	switch msg := msg.(type) {
	case fzfResultMsg:
		if msg.result == "" { return m, nil }
		
		switch msg.action {
		case "open_project":
			targetPath := msg.result
			if !filepath.IsAbs(targetPath) {
				targetPath = filepath.Join(msg.baseDir, msg.result)
			}
			if _, err := os.Stat(targetPath); os.IsNotExist(err) {
				os.MkdirAll(targetPath, 0755)
			}
			os.Chdir(targetPath)
			AddRecentProject(targetPath)
			cfg, _ := InitEnvironment()
			m.Config = cfg
			items := getVHDLFilesTree(".", cfg, m.ExpandedNodes)
			m.FileList.SetItems(items)
			if len(items) > 0 {
				if fi, ok := items[0].(fileItem); ok {
					m.FileView.SetContent(readFileContent(fi.path))
					m.DepsView.SetContent(analyzeDependencies(fi.path))
				}
			}
			m.State = StateMainApp
			return m, func() tea.Msg { return tea.WindowSizeMsg{Width: m.Width, Height: m.Height} }
			
		case "add_file":
			targetName := filepath.Base(msg.result)
			if !strings.HasSuffix(targetName, ".vhd") {
				targetName += ".vhd"
			}
			
			sourcePath := msg.result
			if !filepath.IsAbs(sourcePath) {
				sourcePath = filepath.Join(msg.baseDir, msg.result)
			}
			
			if _, err := os.Stat(sourcePath); err == nil {
				input, _ := os.ReadFile(sourcePath)
				os.WriteFile(targetName, input, 0644)
			} else {
				os.WriteFile(targetName, []byte("library IEEE;\nuse IEEE.STD_LOGIC_1164.ALL;\n\n"), 0644)
			}
			m.FileList.SetItems(getVHDLFilesTree(".", m.Config, m.ExpandedNodes))
			m.State = StateMainApp
			return m, nil
		}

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
		if msg.success && msg.task == "sim" {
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
			items := getFlatVHDLFiles(".", m.Config)
			m.AllFilesList.SetItems(items)
			if len(items) > 0 {
				if fi, ok := m.AllFilesList.SelectedItem().(fileItem); ok {
					m.FileView.SetContent(readFileContent(fi.path))
				}
			}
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
				m.State = StateAddFile
				m.AddFilePicker.CurrentDirectory, _ = os.Getwd()
				return m, m.AddFilePicker.Init()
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
