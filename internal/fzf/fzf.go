package fzf

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func RunFZF(entries []string, fzfPrompt string) (string, error) {
	cmd := exec.Command("fzf", "--prompt", fzfPrompt)
	cmd.Stderr = os.Stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("RunFZF - error to pipe stdin: %w", err)
	}

	go func() {
		defer stdin.Close()
		for _, entry := range entries {
			fmt.Fprintln(stdin, entry)
		}
	}()

	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			fmt.Fprintf(os.Stderr, "fzf exit: %v", exitErr)
		}
		return "", fmt.Errorf("fzf error: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}
