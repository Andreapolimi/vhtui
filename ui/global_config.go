package ui

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

var globalConfigPath = filepath.Join(os.Getenv("HOME"), ".vhtui-global.yaml")

// GlobalConfig stores user-wide settings.
type GlobalConfig struct {
	RecentProjects []string `yaml:"recent_projects"`
}

// LoadGlobalConfig loads the global config.
func LoadGlobalConfig() GlobalConfig {
	var cfg GlobalConfig
	data, err := os.ReadFile(globalConfigPath)
	if err == nil {
		yaml.Unmarshal(data, &cfg)
	}
	return cfg
}

// SaveGlobalConfig saves the global config.
func SaveGlobalConfig(cfg GlobalConfig) {
	data, _ := yaml.Marshal(cfg)
	os.WriteFile(globalConfigPath, data, 0644)
}

// AddRecentProject adds a project path to the recent list.
func AddRecentProject(path string) {
	cfg := LoadGlobalConfig()
	abs, _ := filepath.Abs(path)
	
	// Remove if already exists to move it to the front
	var updated []string
	for _, p := range cfg.RecentProjects {
		if p != abs {
			updated = append(updated, p)
		}
	}
	
	// Prepend
	cfg.RecentProjects = append([]string{abs}, updated...)
	if len(cfg.RecentProjects) > 10 {
		cfg.RecentProjects = cfg.RecentProjects[:10]
	}
	SaveGlobalConfig(cfg)
}
