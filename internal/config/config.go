package config

import "github.com/mrbananaaa/tmux-sessionizer/internal/dir"

type FZFConfig struct {
	Prompt string `mapstructure:"prompt"`
}

type Config struct {
	SearchPaths []dir.Directory `mapstructure:"search_paths"`
	FZF         FZFConfig       `mapstructure:"fzf"`
	Debug       bool            `mapstructure:"debug"`
}
