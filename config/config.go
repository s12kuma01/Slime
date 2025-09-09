package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Bot      BotConfig      `toml:"bot"`
	Database DatabaseConfig `toml:"database"`
	Logging  LoggingConfig  `toml:"logging"`
}

type BotConfig struct {
	Token       string `toml:"token"`
	Prefix      string `toml:"prefix"`
	GuildID     string `toml:"guild_id,omitempty"`
	Description string `toml:"description"`
}

type DatabaseConfig struct {
	Path string `toml:"path"`
}

type LoggingConfig struct {
	Level string `toml:"level"`
	File  string `toml:"file"`
}

func LoadConfig(path string) (*Config, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil, fmt.Errorf("設定ファイルが見つかりません: %s", path)
	}

	var config Config
	if _, err := toml.DecodeFile(path, &config); err != nil {
		return nil, fmt.Errorf("設定ファイルの読み込みに失敗しました: %w", err)
	}

	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("設定の検証に失敗しました: %w", err)
	}

	return &config, nil
}

func validateConfig(config *Config) error {
	if config.Bot.Token == "" {
		return fmt.Errorf("botトークンが設定されていません")
	}
	if config.Bot.Prefix == "" {
		config.Bot.Prefix = "!"
	}
	if config.Database.Path == "" {
		config.Database.Path = "data/athena.db"
	}
	if config.Logging.Level == "" {
		config.Logging.Level = "info"
	}
	return nil
}