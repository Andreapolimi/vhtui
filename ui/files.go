package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/charmbracelet/bubbles/list"
)

// fileItem represents a VHDL file in the list.
type fileItem struct {
	id          string
	title       string
	path        string
	role        string
	depth       int
	hasChildren bool
	expanded    bool
	isTop       bool
}

// projectItem represents a recent project in the project menu.
type projectItem struct {
	path string
}

func (i projectItem) Title() string       { return i.path }
func (i projectItem) Description() string { return "" }
func (i projectItem) FilterValue() string { return i.path }

func (i fileItem) roleChar() string {
	switch i.role {
	case "testbench": return "T"
	case "package": return "P"
	case "disabled": return "-"
	default: return "S"
	}
}

func (i fileItem) Title() string {
	indent := strings.Repeat("  ", i.depth)
	var icon string
	if i.hasChildren {
		if i.expanded {
			icon = "▼ "
		} else {
			icon = "▶ "
		}
	} else {
		icon = "  "
	}
	
	topMarker := ""
	if i.isTop {
		topMarker = "(TOP) "
	}
	
	return fmt.Sprintf("%s%s[%s] %s%s", indent, icon, i.roleChar(), topMarker, i.title)
}
func (i fileItem) Description() string { return i.path }
func (i fileItem) FilterValue() string { return i.title }

type VHDLModule struct {
	Path         string
	Name         string
	Dependencies []string
}

var (
	entityRegex     = regexp.MustCompile(`(?i)entity\s+([a-zA-Z0-9_]+)\s+is`)
	entityInstRegex = regexp.MustCompile(`(?i)[a-zA-Z0-9_]+\s*:\s*entity\s+[a-zA-Z0-9_]+\.([a-zA-Z0-9_]+)`)
	compInstRegex   = regexp.MustCompile(`(?i)[a-zA-Z0-9_]+\s*:\s*([a-zA-Z0-9_]+)\s+(?:port|generic)\s+map`)
)

func parseVHDLFile(path string) VHDLModule {
	content, _ := os.ReadFile(path)
	str := string(content)
	
	mod := VHDLModule{Path: path}
	
	if m := entityRegex.FindStringSubmatch(str); len(m) > 1 {
		mod.Name = strings.ToLower(m[1])
	} else {
		base := filepath.Base(path)
		mod.Name = strings.ToLower(strings.TrimSuffix(base, ".vhd"))
	}
	
	deps := make(map[string]bool)
	for _, m := range entityInstRegex.FindAllStringSubmatch(str, -1) {
		deps[strings.ToLower(m[1])] = true
	}
	for _, m := range compInstRegex.FindAllStringSubmatch(str, -1) {
		deps[strings.ToLower(m[1])] = true
	}
	
	for dep := range deps {
		mod.Dependencies = append(mod.Dependencies, dep)
	}
	return mod
}

// getVHDLFilesTree reads the current directory and returns a hierarchical list of .vhd files.
func getVHDLFilesTree(dir string, cfg Config, expanded map[string]bool) []list.Item {
	var items []list.Item

	entries, err := os.ReadDir(dir)
	if err != nil {
		return items
	}

	var allPaths []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".vhd") {
			allPaths = append(allPaths, filepath.Join(dir, entry.Name()))
		}
	}
	
	modules := make(map[string]VHDLModule)
	nameToPath := make(map[string]string)
	for _, p := range allPaths {
		mod := parseVHDLFile(p)
		modules[p] = mod
		nameToPath[mod.Name] = p
	}
	
	isDep := make(map[string]bool)
	for path, mod := range modules {
		role := cfg.Files[filepath.Base(path)]
		if role == "disabled" { continue }
		for _, dep := range mod.Dependencies {
			isDep[dep] = true
		}
	}
	
	var traverse func(path string, depth int, pathStack []string)
	traverse = func(path string, depth int, pathStack []string) {
		for _, p := range pathStack {
			if p == path { return } // prevent circular
		}
		
		role := cfg.Files[filepath.Base(path)]
		if role == "disabled" { return }
		
		mod := modules[path]
		isTop := (path == cfg.TopSource || path == cfg.TopTestbench)
		
		var actualDeps []string
		for _, d := range mod.Dependencies {
			if dp, ok := nameToPath[d]; ok && dp != path {
				actualDeps = append(actualDeps, dp)
			}
		}
		
		hasChildren := len(actualDeps) > 0
		treeID := strings.Join(append(pathStack, path), "->")
		isExpanded := expanded[treeID]
		
		items = append(items, fileItem{
			id:          treeID,
			title:       filepath.Base(path),
			path:        path,
			role:        role,
			depth:       depth,
			hasChildren: hasChildren,
			expanded:    isExpanded,
			isTop:       isTop,
		})
		
		if isExpanded {
			newStack := append([]string{}, pathStack...)
			newStack = append(newStack, path)
			for _, d := range actualDeps {
				traverse(d, depth+1, newStack)
			}
		}
	}
	
	var roots []string
	if cfg.TopSource != "" { roots = append(roots, cfg.TopSource) }
	if cfg.TopTestbench != "" { roots = append(roots, cfg.TopTestbench) }
	
	for path, mod := range modules {
		role := cfg.Files[filepath.Base(path)]
		if role == "disabled" { continue }
		
		isExplicitTop := (path == cfg.TopSource || path == cfg.TopTestbench)
		if !isExplicitTop && !isDep[mod.Name] {
			roots = append(roots, path)
		}
	}
	
	renderedRoot := make(map[string]bool)
	for _, r := range roots {
		if !renderedRoot[r] {
			traverse(r, 0, nil)
			renderedRoot[r] = true
		}
	}

	return items
}

// getTreeFiles returns a flat slice of all files in the dependency tree of the given top module.
func getTreeFiles(dir string, cfg Config, topPath string) []string {
	var files []string
	if topPath == "" {
		return files
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return files
	}

	var allPaths []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".vhd") {
			allPaths = append(allPaths, filepath.Join(dir, entry.Name()))
		}
	}
	
	modules := make(map[string]VHDLModule)
	nameToPath := make(map[string]string)
	for _, p := range allPaths {
		mod := parseVHDLFile(p)
		modules[p] = mod
		nameToPath[mod.Name] = p
	}

	visited := make(map[string]bool)
	var traverse func(path string)
	traverse = func(path string) {
		if visited[path] { return }
		
		role := cfg.Files[filepath.Base(path)]
		if role == "disabled" { return }
		
		visited[path] = true
		files = append(files, path)
		
		mod := modules[path]
		for _, d := range mod.Dependencies {
			if dp, ok := nameToPath[d]; ok && dp != path {
				traverse(dp)
			}
		}
	}
	
	// Force include all packages first
	for _, p := range allPaths {
		if cfg.Files[filepath.Base(p)] == "package" {
			traverse(p)
		}
	}

	traverse(topPath)
	return files
}

// getFlatVHDLFiles returns all VHDL files in a flat structure for the AllFiles menu.
func getFlatVHDLFiles(dir string, cfg Config) []list.Item {
	var items []list.Item
	entries, err := os.ReadDir(dir)
	if err != nil {
		return items
	}
	
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".vhd") {
			role := cfg.Files[entry.Name()]
			if role == "" { role = "source" }
			
			path := filepath.Join(dir, entry.Name())
			isTop := (path == cfg.TopSource || path == cfg.TopTestbench)
			
			items = append(items, fileItem{
				title: entry.Name(),
				path: path,
				role: role,
				isTop: isTop,
				depth: 0,
			})
		}
	}
	return items
}

// readFileContent reads the content of a file.
func readFileContent(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return "Error reading file: " + err.Error()
	}
	return string(content)
}

// browserItem represents a file or directory in the file browser.
type browserItem struct {
	name  string
	path  string
	isDir bool
}

func (i browserItem) Title() string {
	if i.isDir {
		return "📁 " + i.name
	}
	return "📄 " + i.name
}

func (i browserItem) Description() string {
	return i.path
}

func (i browserItem) FilterValue() string {
	return i.name
}

// getBrowserItems returns the contents of a directory as list items.
// If allowedExts is not empty, only directories and files matching the extensions are included.
func getBrowserItems(dir string, allowedExts []string) []list.Item {
	var items []list.Item
	entries, err := os.ReadDir(dir)
	if err != nil {
		return items
	}

	for _, entry := range entries {
		isHidden := strings.HasPrefix(entry.Name(), ".")
		if isHidden {
			continue
		}

		if !entry.IsDir() && len(allowedExts) > 0 {
			allowed := false
			for _, ext := range allowedExts {
				if strings.HasSuffix(entry.Name(), ext) {
					allowed = true
					break
				}
			}
			if !allowed {
				continue
			}
		}

		items = append(items, browserItem{
			name:  entry.Name(),
			path:  filepath.Join(dir, entry.Name()),
			isDir: entry.IsDir(),
		})
	}
	return items
}
