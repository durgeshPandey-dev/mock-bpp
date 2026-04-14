package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type ServerConfig struct {
	Port string `yaml:"port"`
}

type DefaultsConfig struct {
	Version     string `yaml:"version"`
	CountryCode string `yaml:"country_code"`
	CityCode    string `yaml:"city_code"`
	BppId       string `yaml:"bpp_id"`
	BppUri      string `yaml:"bpp_uri"`
	Domain      string `yaml:"domain"`
}

type CallbackConfig struct {
	// Enabled controls whether async on_* callbacks are sent.
	Enabled bool `yaml:"enabled"`
	// DelayMs is the simulated processing delay before sending the callback.
	DelayMs int `yaml:"delay_ms"`
	// TimeoutMs is the HTTP client timeout for the callback request.
	TimeoutMs int `yaml:"timeout_ms"`
	// BaseURI is the base URL of the ONIX adapter BPP caller endpoint.
	// e.g. "http://localhost:8002" → callback goes to {BaseURI}/bpp/caller/on_{action}
	BaseURI string `yaml:"base_uri"`
	// Actions lets you enable/disable callbacks per action. Missing action = enabled.
	Actions map[string]bool `yaml:"actions"`
}

type OverridesConfig struct {
	// File path to a JSON file with static response overrides keyed by action name.
	// If an action key exists, that static payload is used instead of dynamic generation.
	File string `yaml:"file"`
}

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Defaults  DefaultsConfig  `yaml:"defaults"`
	Callback  CallbackConfig  `yaml:"callback"`
	Overrides OverridesConfig `yaml:"overrides"`
}

// Load reads and parses the YAML config file at path.
// Path can be overridden via CONFIG_FILE env var.
func Load(path string) (*Config, error) {
	if p := os.Getenv("CONFIG_FILE"); p != "" {
		path = p
	}
	if path == "" {
		path = "/app/config/config.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Apply defaults
	if cfg.Server.Port == "" {
		cfg.Server.Port = ":9002"
	}
	if cfg.Defaults.Version == "" {
		cfg.Defaults.Version = "1.0.0"
	}
	if cfg.Defaults.Domain == "" {
		cfg.Defaults.Domain = "ev_charging_network"
	}
	if cfg.Defaults.CountryCode == "" {
		cfg.Defaults.CountryCode = "IND"
	}
	if cfg.Defaults.CityCode == "" {
		cfg.Defaults.CityCode = "std:080"
	}
	if cfg.Callback.TimeoutMs == 0 {
		cfg.Callback.TimeoutMs = 10000
	}

	// Allow env overrides for deployment
	if v := os.Getenv("BPP_ID"); v != "" {
		cfg.Defaults.BppId = v
	}
	if v := os.Getenv("BPP_URI"); v != "" {
		cfg.Defaults.BppUri = v
	}
	if v := os.Getenv("CALLBACK_BASE_URI"); v != "" {
		cfg.Callback.BaseURI = v
	}

	return &cfg, nil
}

// CallbackEnabled returns true if the callback for the given action should fire.
func (c *Config) CallbackEnabled(action string) bool {
	if !c.Callback.Enabled {
		return false
	}
	if c.Callback.Actions != nil {
		if enabled, ok := c.Callback.Actions[action]; ok {
			return enabled
		}
	}
	return true
}
