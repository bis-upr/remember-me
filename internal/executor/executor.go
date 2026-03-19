package executor

import (
	"fmt"
	"os"
	"os/exec"
)

// ExecuteRun runs a shell command through /bin/sh -c and streams its output
func ExecuteRun(commandStr string) error {
	if commandStr == "" {
		return fmt.Errorf("empty command")
	}

	// Use /bin/sh -c to support shell features like &&, ||, |, etc.
	cmd := exec.Command("/bin/sh", "-c", commandStr)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("command execution failed: %w", err)
	}

	return nil
}
