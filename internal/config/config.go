package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config is the on-disk shape of config.json.
type Config struct {
	Port        int          `json:"port"`
	AdminPort   int          `json:"admin_port"`
	Strategy    string       `json:"strategy"`
	HealthCheck HealthConfig `json:"health_check"`
	Backends    []string     `json:"backends"`
}

type HealthConfig struct {
	IntervalSeconds int    `json:"interval_seconds"`
	TimeoutSeconds  int    `json:"timeout_seconds"`
	Path            string `json:"path"`
}

// Load reads and validates a config file, filling in sensible defaults
// for anything the user left out.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	c.applyDefaults()
	if err := c.validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

func (c *Config) applyDefaults() {
	if c.Port == 0 {
		c.Port = 8080
	}
	if c.AdminPort == 0 {
		c.AdminPort = 8081
	}
	if c.Strategy == "" {
		c.Strategy = "round_robin"
	}
	if c.HealthCheck.IntervalSeconds == 0 {
		c.HealthCheck.IntervalSeconds = 10
	}
	if c.HealthCheck.TimeoutSeconds == 0 {
		c.HealthCheck.TimeoutSeconds = 2
	}
	if c.HealthCheck.Path == "" {
		c.HealthCheck.Path = "/"
	}
}

func (c *Config) validate() error {
	if len(c.Backends) == 0 {
		return fmt.Errorf("at least one backend is required")
	}
	if c.Port == c.AdminPort {
		return fmt.Errorf("port and admin_port must differ (both %d)", c.Port)
	}
	return nil
}
