package ping

import (
	"context"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/s12kuma01/Athena/commands"
)

type PingCommand struct{}

func New() *PingCommand {
	return &PingCommand{}
}

func (c *PingCommand) Name() string {
	return "ping"
}

func (c *PingCommand) Description() string {
	return "BOTの応答時間を確認します"
}

func (c *PingCommand) Type() commands.CommandType {
	return commands.SlashCommand
}

func (c *PingCommand) Category() string {
	return "ユーティリティ"
}

func (c *PingCommand) Permissions() []discord.Permissions {
	return []discord.Permissions{}
}

func (c *PingCommand) Options() []discord.ApplicationCommandOption {
	return []discord.ApplicationCommandOption{}
}

func (c *PingCommand) Execute(ctx context.Context, event *events.ApplicationCommandInteractionCreate) error {
	startTime := time.Now()
	
	cmdCtx := commands.NewCommandContext(event)
	
	embed := discord.NewEmbedBuilder().
		SetTitle("🏓 Pong!").
		SetColor(0x00ff00).
		SetTimestamp(time.Now()).
		Build()

	if err := cmdCtx.ReplyEmbed(embed, false); err != nil {
		return err
	}

	latency := time.Since(startTime)
	
	updatedEmbed := discord.NewEmbedBuilder().
		SetTitle("🏓 Pong!").
		SetDescription("レスポンス時間の測定中...").
		SetColor(0x00ff00).
		AddField("📡 レスポンス時間", latency.String(), true).
		AddField("🌐 WebSocket遅延", "計算中...", true).
		SetTimestamp(time.Now()).
		Build()

	return event.UpdateInteractionResponse(discord.MessageUpdate{
		Embeds: &[]discord.Embed{updatedEmbed},
	})
}