package cmd

import (
	"fmt"
	"os"

	"github.com/mrbananaaa/tmux-sessionizer/internal/config"
	"github.com/mrbananaaa/tmux-sessionizer/internal/consts"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfg *config.Config

var rootCmd = &cobra.Command{
	Use:   consts.AppName,
	Short: "Tmux session switcher - fuzzy find and switch sessions",
	Long: `A fast and intuitive tmux session switcher.
    
Quickly find and switch between your tmux sessions or create new ones.
Uses fzf for fuzzy finding and can automatically create sessions.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return initConfig()
	},
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to tmux-sessionizer!")
		fmt.Println("Use 'tmux-sessionizer --help' to see available commands.")
	},
	Version: consts.AppVersion,
}

func init() {
	rootCmd.PersistentFlags().BoolP("debug", "d", false, "Enable debug output")
	rootCmd.PersistentFlags().StringP("config", "c", "", "Config file path (default to $HOME/.config/tmux-sessionizer/config.yaml)")

	viper.BindPFlag("debug", rootCmd.PersistentFlags().Lookup("debug"))
	viper.BindPFlag("config", rootCmd.PersistentFlags().Lookup("config"))
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error executing program: %v\n", err)
		os.Exit(1)
	}
}
