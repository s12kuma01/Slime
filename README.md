# Athena - Discord多機能BOT

Go言語とDisgoライブラリを使用したモジュール式Discord BOTです。

## 機能

- スラッシュコマンドサポート
- モジュール化されたコマンドシステム
- SQLite3データベース統合
- TOML設定管理
- 構造化ログ出力
- Wire依存性注入

## 技術スタック

- **言語**: Go 1.25.1
- **Discord API**: [Disgo](https://github.com/disgoorg/disgo)
- **データベース**: SQLite3
- **設定管理**: TOML
- **依存性注入**: Wire
- **ログ**: slog (標準ライブラリ)

## セットアップ

### 1. 依存関係のインストール

```bash
go mod tidy
```

### 2. 設定ファイルの作成

```bash
cp config.toml.example config.toml
```

`config.toml`を編集してDiscord BOTトークンを設定してください。

### 3. Wire DIコードの生成

```bash
go run github.com/google/wire/cmd/wire ./di
```

### 4. ビルドと実行

```bash
# ビルド
go build -o athena ./cmd/athena

# 実行
./athena
```

## プロジェクト構造

```
athena/
├── bot/                 # BOT本体のロジック
├── commands/            # コマンドハンドラー
│   ├── interface.go     # コマンドインターフェース
│   ├── registry.go      # コマンド登録システム
│   └── ping/            # サンプルコマンド
├── config/              # 設定管理
├── database/            # データベース層
├── di/                  # Wire依存性注入
├── handlers/            # イベントハンドラー
├── logger/              # ロギング
└── cmd/athena/          # メインエントリーポイント
```

## コマンドの追加方法

新しいコマンドを追加するには：

1. `commands/`ディレクトリに新しいパッケージを作成
2. `commands.Command`インターフェースを実装
3. `di/providers.go`にプロバイダー関数を追加
4. Wire設定を更新

### コマンド実装例

```go
package example

import (
    "context"
    "github.com/disgoorg/disgo/discord"
    "github.com/disgoorg/disgo/events"
    "github.com/user/athena/commands"
)

type ExampleCommand struct{}

func New() *ExampleCommand {
    return &ExampleCommand{}
}

func (c *ExampleCommand) Name() string {
    return "example"
}

func (c *ExampleCommand) Description() string {
    return "サンプルコマンド"
}

func (c *ExampleCommand) Type() commands.CommandType {
    return commands.SlashCommand
}

func (c *ExampleCommand) Category() string {
    return "一般"
}

func (c *ExampleCommand) Permissions() []discord.Permission {
    return []discord.Permission{}
}

func (c *ExampleCommand) Options() []discord.ApplicationCommandOption {
    return []discord.ApplicationCommandOption{}
}

func (c *ExampleCommand) Execute(ctx context.Context, event *events.ApplicationCommandInteractionCreate) error {
    cmdCtx := commands.NewCommandContext(event)
    return cmdCtx.Reply("Hello, World!", false)
}
```

## 設定オプション

`config.toml`で以下の設定が可能です：

```toml
[bot]
token = "YOUR_BOT_TOKEN"          # Discord BOTトークン
prefix = "!"                     # メッセージコマンドプレフィックス
guild_id = ""                    # 開発用ギルドID
description = "Athena BOT"       # BOTの説明

[database]
path = "data/athena.db"          # SQLiteファイルパス

[logging]
level = "info"                   # ログレベル (debug/info/warn/error)
file = ""                        # ログファイルパス（空の場合は標準出力のみ）
```

## ライセンス

このプロジェクトはMITライセンスの下で公開されています。