package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"remember-me/internal/config"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the default configuration",
	Long:  `Creates a default config.json in the standard user configuration directory.`,
	Run: func(cmd *cobra.Command, args []string) {
		configDir, err := os.UserConfigDir()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error getting user config directory: %v\n", err)
			return
		}

		remeDir := filepath.Join(configDir, "reme")
		if err := os.MkdirAll(remeDir, 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error creating config directory: %v\n", err)
			return
		}

		configFile := filepath.Join(remeDir, "config.json")
		if _, err := os.Stat(configFile); err == nil {
			fmt.Printf("Configuration already exists at %s\n", configFile)
			return
		}

		defaultConfig := config.Config{
			Commands: []config.Command{
				{
					Name:        "Switch branch",
					Description: "Checkout an existing branch",
					Command:     "git checkout {branch}",
				},
				{
					Name:        "Git status",
					Description: "Check current git status",
					Command:     "git status",
				},
			},
		}

		data, err := json.MarshalIndent(defaultConfig, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating default config: %v\n", err)
			return
		}

		if err := os.WriteFile(configFile, data, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing config file: %v\n", err)
			return
		}

		fmt.Printf("Successfully initialized configuration at %s\n", configFile)
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
