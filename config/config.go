// Package config
package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Logger     logger     `yaml:"logger"`
	Database   database   `yaml:"database"`
	HTTPServer httpserver `yaml:"httpserver"`
	App        app        `yaml:"app"`
	JWT        jwt        `yaml:"jwt"`
}

type app struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

type logger struct {
	Level string `yaml:"level"`
}

type database struct {
	URL          string `yaml:"url"`
	Retries      int    `yaml:"retries"`
	RetryDelay   int    `yaml:"retryDelay"`
	IdleConn     int    `yaml:"idleConn"`
	OpenConn     int    `yaml:"openConn"`
	IdleTimeConn int    `yaml:"idleTimeConn"`
	LifetimeConn int    `yaml:"lifetimeConn"`
}

type httpserver struct {
	Host            string `yaml:"host"`
	Port            string `yaml:"port"`
	ShutdownTimeout int    `yaml:"shutdownTimeout"`
}

type jwt struct {
	Secret   string `yaml:"secret"`
	Duration int    `yaml:"duration"`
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
