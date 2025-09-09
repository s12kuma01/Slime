package bot

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/disgoorg/disgo"
	"github.com/disgoorg/disgo/bot"
	"github.com/disgoorg/disgo/cache"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/gateway"
	"github.com/s12kuma01/Athena/commands"
	"github.com/s12kuma01/Athena/config"
	"github.com/s12kuma01/Athena/handlers"
	"github.com/s12kuma01/Athena/logger"
)

type Bot struct {
	client             bot.Client
	config             *config.Config
	registry           *commands.Registry
	readyHandler       *handlers.ReadyHandler
	messageHandler     *handlers.MessageHandler
	interactionHandler *handlers.InteractionHandler
	logger             *logger.Logger
}

func New(
	cfg *config.Config,
	registry *commands.Registry,
	readyHandler *handlers.ReadyHandler,
	messageHandler *handlers.MessageHandler,
	interactionHandler *handlers.InteractionHandler,
	logger *logger.Logger,
) *Bot {
	return &Bot{
		config:             cfg,
		registry:           registry,
		readyHandler:       readyHandler,
		messageHandler:     messageHandler,
		interactionHandler: interactionHandler,
		logger:             logger,
	}
}

func (b *Bot) Start(ctx context.Context) error {
	b.logger.Info("Athena BOTを起動中...")

	client, err := disgo.New(b.config.Bot.Token,
		bot.WithGatewayConfigOpts(
			gateway.WithIntents(
				gateway.IntentGuilds,
				gateway.IntentGuildMessages,
				gateway.IntentMessageContent,
			),
		),
		bot.WithCacheConfigOpts(
			cache.WithCaches(
				cache.FlagGuilds,
				cache.FlagChannels,
				cache.FlagUsers,
			),
		),
		bot.WithEventListeners(&events.ListenerAdapter{
			OnReady:                       b.readyHandler.OnReady,
			OnMessageCreate:               b.messageHandler.OnMessageCreate,
			OnApplicationCommandInteraction: b.interactionHandler.OnApplicationCommandInteraction,
		}),
	)
	if err != nil {
		return fmt.Errorf("Discordクライアントの作成に失敗しました: %w", err)
	}

	b.client = client

	if err := b.registerCommands(ctx); err != nil {
		return fmt.Errorf("コマンドの登録に失敗しました: %w", err)
	}

	if err := b.client.OpenGateway(ctx); err != nil {
		return fmt.Errorf("Discord Gatewayへの接続に失敗しました: %w", err)
	}

	b.logger.Info("BOTが正常に起動しました。終了するにはCtrl+Cを押してください。")

	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM)
	<-s

	b.logger.Info("シャットダウン中...")
	b.client.Close(ctx)
	
	return nil
}

func (b *Bot) registerCommands(ctx context.Context) error {
	b.logger.Info("コマンドを登録中...")

	commands := b.registry.GetAllCommands()
	discordCommands := make([]discord.ApplicationCommandCreate, 0, len(commands))

	for _, cmd := range commands {
		if cmd.Type() == commands.SlashCommand {
			discordCommand := discord.SlashCommandCreate{
				Name:         cmd.Name(),
				Description:  cmd.Description(),
				Options:      cmd.Options(),
				DefaultMemberPermissions: &discord.Permissions{},
			}
			
			for _, perm := range cmd.Permissions() {
				*discordCommand.DefaultMemberPermissions |= perm
			}

			discordCommands = append(discordCommands, discordCommand)
		}
	}

	var guildID *discord.Snowflake
	if b.config.Bot.GuildID != "" {
		id := discord.Snowflake(0)
		if err := id.UnmarshalText([]byte(b.config.Bot.GuildID)); err != nil {
			return fmt.Errorf("無効なギルドID: %w", err)
		}
		guildID = &id
	}

	if _, err := b.client.Rest().SetGuildCommands(b.client.ApplicationID(), *guildID, discordCommands); err != nil {
		return fmt.Errorf("スラッシュコマンドの登録に失敗しました: %w", err)
	}

	b.logger.Info("コマンドを登録しました", "count", len(discordCommands))
	return nil
}

func (b *Bot) RegisterCommand(cmd commands.Command) error {
	return b.registry.Register(cmd)
}

func (b *Bot) Stop() {
	if b.client != nil {
		b.client.Close(context.Background())
	}
}