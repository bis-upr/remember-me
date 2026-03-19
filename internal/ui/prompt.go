package ui

import (
	"fmt"
	"remember-me/internal/config"

	"github.com/AlecAivazis/survey/v2"
)

// SelectCommand prompts the user to select a command from a list
func SelectCommand(commands []config.Command) (*config.Command, error) {
	options := make([]string, len(commands))
	for i, cmd := range commands {
		// Format: Name - Description [command]
		options[i] = fmt.Sprintf("%-20s - %s \033[2m[%s]\033[0m", cmd.Name, cmd.Description, cmd.Command)
	}

	prompt := &survey.Select{
		Message: "Select a command:",
		Options: options,
	}

	var selectedIndex int
	err := survey.AskOne(prompt, &selectedIndex)
	if err != nil {
		return nil, err
	}

	return &commands[selectedIndex], nil
}

// PromptParameters prompts the user for values for each parameter
func PromptParameters(params []string) (map[string]string, error) {
	values := make(map[string]string)
	for _, param := range params {
		var value string
		prompt := &survey.Input{
			Message: fmt.Sprintf("Enter %s:", param),
		}
		err := survey.AskOne(prompt, &value)
		if err != nil {
			return nil, err
		}
		values[param] = value
	}
	return values, nil
}

// ConfirmExecution asks the user to confirm the final command
func ConfirmExecution(finalCommand string) (bool, error) {
	fmt.Printf("\nPreview: \033[1;32m%s\033[0m\n", finalCommand)
	prompt := &survey.Confirm{
		Message: "Execute?",
		Default: true,
	}

	var confirm bool
	err := survey.AskOne(prompt, &confirm)
	if err != nil {
		return false, err
	}

	return confirm, nil
}
