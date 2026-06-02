package ui

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ModuleConfig stores per-module preferences.
type ModuleConfig struct {
	Modules []string `yaml:"modules"`
	Test    int      `yaml:"test"`
}

// Config represents the application configuration.
type Config struct {
	Modules      map[string]ModuleConfig `yaml:"modules"`
	Files        map[string]string       `yaml:"files"`
	TopSource    string                  `yaml:"top_source"`
	TopTestbench string                  `yaml:"top_testbench"`
}

const (
	configFileName = ".vhdl-tui.yaml"
	hiddenDirName  = ".vhdl-tui"
	wavesDirName   = "waves"
)

// InitEnvironment initializes necessary directories and loads the config.
func InitEnvironment() (Config, error) {
	// Initialize hidden directories
	wavesDirPath := filepath.Join(hiddenDirName, wavesDirName)
	if err := os.MkdirAll(wavesDirPath, 0755); err != nil {
		return Config{}, err
	}

	// Load configuration
	return LoadConfig()
}

// LoadConfig reads the configuration from the YAML file.
func LoadConfig() (Config, error) {
	cfg := Config{
		Modules: make(map[string]ModuleConfig),
		Files:   make(map[string]string),
	}

	data, err := os.ReadFile(configFileName)
	if err != nil {
		if os.IsNotExist(err) {
			// If file doesn't exist, return empty config (it will be saved later)
			return cfg, nil
		}
		return cfg, err
	}

	err = yaml.Unmarshal(data, &cfg)
	if cfg.Modules == nil {
		cfg.Modules = make(map[string]ModuleConfig)
	}
	if cfg.Files == nil {
		cfg.Files = make(map[string]string)
	}
	return cfg, err
}

// SaveConfig writes the configuration to the YAML file.
func SaveConfig(cfg Config) error {
	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(configFileName, data, 0644)
}
