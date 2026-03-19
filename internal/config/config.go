package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

type Command struct {
	Name        string `mapstructure:"name"`
	Description string `mapstructure:"description"`
	Command     string `mapstructure:"command"`
}

type Config struct {
	Commands []Command `mapstructure:"commands"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.AddConfigPath(".")

	// Platform-agnostic config directory (e.g., ~/.config/reme or %AppData%/reme)
	if configDir, err := os.UserConfigDir(); err == nil {
		viper.AddConfigPath(filepath.Join(configDir, "reme"))
	}

	// Legacy/Backup home directory path
	if homeDir, err := os.UserHomeDir(); err == nil {
		viper.AddConfigPath(filepath.Join(homeDir, ".reme"))
	}

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("could not read config file: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("could not unmarshal config: %w", err)
	}

	return &config, nil
}

// ExtractParameters finds all {param} in the command string and returns unique parameter names
func (c *Command) ExtractParameters() []string {
	var params []string
	seen := make(map[string]bool)

	start := -1
	for i, r := range c.Command {
		if r == '{' {
			start = i + 1
		} else if r == '}' && start != -1 {
			param := c.Command[start:i]
			if !seen[param] {
				params = append(params, param)
				seen[param] = true
			}
			start = -1
		}
	}
	return params
}

// ReplaceParameters replaces placeholders in the command string with actual values
func (c *Command) ReplaceParameters(values map[string]string) string {
	result := c.Command
	for k, v := range values {
		placeholder := fmt.Sprintf("{%s}", k)
		// Escaping single quotes and wrapping in single quotes for shell safety
		safeValue := "'" + strings.ReplaceAll(v, "'", "'\\''") + "'"
		result = strings.ReplaceAll(result, placeholder, safeValue)
	}
	return result
}
