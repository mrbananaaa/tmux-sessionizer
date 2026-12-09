package tmux

import (
	"fmt"
	"log"
	"os"
	"os/exec"
)

var tmuxPath string

func init() {
	var err error

	tmuxPath, err = exec.LookPath("tmux")
	if err != nil {
		log.Fatalf("Required executable not found in PATH: %v", err)
	}
}

func CreateSession(sessionName, dir string) error {
	cmd := exec.Command(tmuxPath, "new-session", "-d", "-s", sessionName, "-c", dir)
	return cmd.Run()
}

// HasSession check if tmux already open these session
func HasSession(sessionName string) bool {
	if sessionName == "" {
		return false
	}

	cmd := exec.Command(tmuxPath, "has-session", "-t", "="+sessionName)
	err := cmd.Run()
	if err == nil {
		return true
	}
	// Exit code 1 simply means the session (or tmux server) does not exist
	if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
		return false
	}
	// Any other error means tmuxPath failed to execute
	return false
}

// AttachOrSwitch check is currently already inside a tmux session
// if yes switch to the specified sessionName if not attach
// the specified sessionName
func AttachOrSwitch(sessionName string) error {
	target := "=" + sessionName

	if os.Getenv("TMUX") == "" {
		cmd := exec.Command(tmuxPath, "attach", "-t", target)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		return cmd.Run()
	} else {
		cmd := exec.Command(tmuxPath, "switch-client", "-t", target)
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("failed to switch: %v\n%s", err, output)
		}
		return nil
	}
}
