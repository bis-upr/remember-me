package cmd

import (
	"fmt"
	"os"
	"remember-me/internal/config"
	"remember-me/internal/executor"
	"remember-me/internal/ui"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "reme",
	Short: "Interactive CLI Command Palette",
	Long:  `A cross-platform CLI tool that allows users to store, search, parameterize, and execute reusable shell commands interactively.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
			return
		}

		if len(cfg.Commands) == 0 {
			fmt.Println("No commands found in config.json")
			return
		}

		selected, err := ui.SelectCommand(cfg.Commands)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nCommand selection cancelled\n")
			return
		}

		params := selected.ExtractParameters()
		var values map[string]string
		if len(params) > 0 {
			values, err = ui.PromptParameters(params)
			if err != nil {
				fmt.Fprintf(os.Stderr, "\nParameter input cancelled\n")
				return
			}
		}

		finalCmd := selected.ReplaceParameters(values)

		confirm, err := ui.ConfirmExecution(finalCmd)
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nExecution cancelled\n")
			return
		}

		if confirm {
			err = executor.ExecuteRun(finalCmd)
			if err != nil {
				fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
			}
		} else {
			fmt.Println("Cancelled.")
		}
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Root command flags and subcommands will be added here
}
