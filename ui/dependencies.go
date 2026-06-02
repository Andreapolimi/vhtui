package ui

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// analyzeDependencies parses a VHDL file to find included packages and instantiated components.
func analyzeDependencies(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return "Error reading file: " + err.Error()
	}

	text := string(content)

	// Regex for packages: "use ieee.std_logic_1164.all;"
	pkgRe := regexp.MustCompile(`(?i)^\s*use\s+([a-z0-9_.]+);`)
	
	// Regex for component instantiations: "inst_name : component_name" or "inst_name : entity work.entity_name"
	instRe := regexp.MustCompile(`(?i)^\s*[a-z0-9_]+\s*:\s*(?:entity\s+work\.|component\s+)?([a-z0-9_]+)\b`)
	
	// Regex for component declarations: "component name is"
	compDeclRe := regexp.MustCompile(`(?i)^\s*component\s+([a-z0-9_]+)\s+is`)

	var packages []string
	var instances []string
	var components []string

	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if m := pkgRe.FindStringSubmatch(line); len(m) > 1 {
			packages = append(packages, m[1])
		} else if m := compDeclRe.FindStringSubmatch(line); len(m) > 1 {
			components = append(components, m[1])
		} else if m := instRe.FindStringSubmatch(line); len(m) > 1 {
			// Basic heuristic to avoid keywords
			name := strings.ToLower(m[1])
			if name != "process" && name != "block" {
				instances = append(instances, m[1])
			}
		}
	}

	var sb strings.Builder
	sb.WriteString("📦 Dependencies for " + path + "\n\n")

	if len(packages) > 0 {
		sb.WriteString("📚 Packages:\n")
		for _, pkg := range packages {
			sb.WriteString(fmt.Sprintf("  ├─ %s\n", pkg))
		}
		sb.WriteString("\n")
	}

	if len(components) > 0 {
		sb.WriteString("🧩 Component Declarations:\n")
		for _, comp := range components {
			sb.WriteString(fmt.Sprintf("  ├─ %s\n", comp))
		}
		sb.WriteString("\n")
	}

	if len(instances) > 0 {
		sb.WriteString("⚙️  Instantiations:\n")
		for _, inst := range instances {
			sb.WriteString(fmt.Sprintf("  ├─ %s\n", inst))
		}
		sb.WriteString("\n")
	}

	if len(packages) == 0 && len(components) == 0 && len(instances) == 0 {
		sb.WriteString("No explicit dependencies found.")
	}

	return sb.String()
}
