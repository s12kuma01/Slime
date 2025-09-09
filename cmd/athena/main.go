package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/s12kuma01/Athena/di"
)

func main() {
	var configPath string
	flag.StringVar(&configPath, "config", "config.toml", "設定ファイルのパス")
	flag.Parse()

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("設定ファイルが見つかりません: %s\n", configPath)
	}

	bot, cleanup, err := di.InitializeBot(configPath)
	if err != nil {
		log.Fatalf("BOTの初期化に失敗しました: %v\n", err)
	}
	defer cleanup()

	ctx := context.Background()
	if err := bot.Start(ctx); err != nil {
		log.Fatalf("BOTの起動に失敗しました: %v\n", err)
	}
}