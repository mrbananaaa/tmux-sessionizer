/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"

	"github.com/mrbananaaa/tmux-sessionizer/internal/dir"
	"github.com/mrbananaaa/tmux-sessionizer/internal/fzf"
	"github.com/mrbananaaa/tmux-sessionizer/internal/tmux"
	"github.com/spf13/cobra"
)

// switchCmd represents the switch command
var switchCmd = &cobra.Command{
	Use:   "switch",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: runSwitch,
}

func runSwitch(cmd *cobra.Command, args []string) error {
	dirs, err := dir.GetDirectories(cfg.SearchPaths)
	if err != nil {
		return fmt.Errorf("runSwitch - Failed to get directories: %w", err)
	}

	if len(dirs) == 0 {
		fmt.Println("Nothing found in search directories")
		return nil
	}

	selected, err := fzf.RunFZF(dirs, cfg.FZF.Prompt)
	if err != nil {
		return fmt.Errorf("runSwitch - Error running fzf: %w", err)
	}

	sessionName := tmux.ResolveSessionName(selected)

	if !tmux.HasSession(sessionName) {
		if err := tmux.CreateSession(sessionName, selected); err != nil {
			return fmt.Errorf("runSwitch - Failed to create tmux session: %w", err)
		}
	}

	if err := tmux.AttachOrSwitch(sessionName); err != nil {
		return fmt.Errorf("runSwitch - Failed to attach or switch tmux session: %w", err)
	}

	return nil
}

func init() {
	rootCmd.AddCommand(switchCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// switchCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// switchCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
