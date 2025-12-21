package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	API      APIConfig      `yaml:"api"`
	Defaults DefaultsConfig `yaml:"defaults"`
}

type APIConfig struct {
	Provider string `yaml:"provider"`
	Key      string `yaml:"key"`
	Model    string `yaml:"model"`
}

type DefaultsConfig struct {
	Language   string `yaml:"language"`
	TimeLimit  string `yaml:"time_limit"`
	Difficulty string `yaml:"difficulty"`
}

func DefaultConfig() *Config {
	return &Config{
		API: APIConfig{
			Provider: "anthropic",
			Key:      "${LLM_API_KEY}",
			Model:    "claude-sonnet-4-20250514",
		},
		Defaults: DefaultsConfig{
			Language:   "go",
			TimeLimit:  "25m",
			Difficulty: "medium",
		},
	}
}

func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".codepractice"), nil
}

func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

func Load() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// Create default config
		cfg := DefaultConfig()
		if err := Save(cfg); err != nil {
			return nil, err
		}
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func Save(cfg *Config) error {
	dir, err := ConfigDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	path, err := ConfigPath()
	if err != nil {
		return err
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
