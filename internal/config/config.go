package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Server   ServerConfig    `yaml:"server"`
	Logging  LoggingConfig   `yaml:"logging"`
	Webhooks []WebhookConfig `yaml:"webhooks"`
}

// ServerConfig contains server settings
type ServerConfig struct {
	Port string `yaml:"port"`
	Host string `yaml:"host"`
}

// LoggingConfig contains logging settings
type LoggingConfig struct {
	FilePath string `yaml:"file_path"`
	Level    string `yaml:"level"`
}

// WebhookConfig represents a single webhook configuration
type WebhookConfig struct {
	Token       string `yaml:"token"`
	Command     string `yaml:"command"`
	Description string `yaml:"description"`
}

// Load reads and parses the configuration file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Server.Port == "" {
		return fmt.Errorf("server port is required")
	}

	if len(c.Webhooks) == 0 {
		return fmt.Errorf("at least one webhook must be configured")
	}

	tokens := make(map[string]bool)
	for i, wh := range c.Webhooks {
		if wh.Token == "" {
			return fmt.Errorf("webhook #%d: token is required", i)
		}
		if wh.Command == "" {
			return fmt.Errorf("webhook #%d: command is required", i)
		}
		if tokens[wh.Token] {
			return fmt.Errorf("webhook #%d: duplicate token '%s'", i, wh.Token)
		}
		tokens[wh.Token] = true
	}

	return nil
}

// FindWebhook returns webhook config by token
func (c *Config) FindWebhook(token string) *WebhookConfig {
	for _, wh := range c.Webhooks {
		if wh.Token == token {
			return &wh
		}
	}
	return nil
}

