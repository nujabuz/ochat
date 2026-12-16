// Package config
package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Logger logger `yaml:"logger"`
}

type logger struct {
	Level string `yaml:"level"`
}

func Load(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config - Load - os.ReadFile: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(file, &cfg); err != nil {
		return nil, fmt.Errorf("config - Load - yaml.Unmarshal: %w", err)
	}

	return &cfg, nil
}
