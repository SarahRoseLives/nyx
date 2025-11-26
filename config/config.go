package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// User defines the structure for a user in the config
type User struct {
	Username       string   `yaml:"username"`
	PasswordHash   string   `yaml:"password_hash,omitempty"`
	AuthorizedKeys []string `yaml:"authorized_keys,omitempty"`
}

// Config defines the top-level YAML structure
type Config struct {
	WelcomeMessage     string `yaml:"welcome_message"`
	PersistentIdentity bool   `yaml:"persistent_identity"` // New field
	Users              []User `yaml:"users"`
}

// GetPath returns the location of config.yaml in the ROOT directory
func GetPath() string {
	cwd, _ := os.Getwd()
	return filepath.Join(cwd, "config.yaml")
}

// Load reads the config file. It returns an error if the file is missing.
func Load() (*Config, error) {
	path := GetPath()

	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("config file not found at %s. Please create one", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid YAML format: %v", err)
	}

	return &cfg, nil
}