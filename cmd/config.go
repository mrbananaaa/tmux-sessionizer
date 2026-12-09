package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mrbananaaa/tmux-sessionizer/internal/consts"
	"github.com/mrbananaaa/tmux-sessionizer/internal/dir"
	"github.com/spf13/viper"
)

func initConfig() error {
	cfgFile := viper.GetString("config")

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home dir: %w", err)
		}

		cfgPath := filepath.Join(home, ".config", consts.AppName)
		viper.AddConfigPath(cfgPath)
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.AutomaticEnv()
	viper.SetEnvPrefix("TMUX_SWITCHER")

	if err := setDefaults(); err != nil {
		return fmt.Errorf("failed to set default config values: %w", err)
	}

	var configNotFound viper.ConfigFileNotFoundError
	if err := viper.ReadInConfig(); err != nil {
		if errors.As(err, &configNotFound) && cfgFile == "" {
			return fmt.Errorf("config file not found: %w", err)
		} else {
			return fmt.Errorf("unknown reading config error: %w", err)
		}
	}

	if err := viper.Unmarshal(&cfg); err != nil {
		return fmt.Errorf("unable to decode config: %w", err)
	}

	if viper.GetBool("debug") {
		fmt.Println("config initialized...")
	}

	return nil
}

func setDefaults() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("setDefaults - failed getting user dir: %w", err)
	}

	// default config for the &cfg
	defaultSearchPaths := []dir.Directory{
		{
			Path:      filepath.Join(home, ".nix"),
			Recursive: false,
		},
	}

	viper.SetDefault("search_paths", defaultSearchPaths)
	viper.SetDefault("fzf.prompt", "Select Project: ")
	viper.SetDefault("debug", false)

	return nil
}
