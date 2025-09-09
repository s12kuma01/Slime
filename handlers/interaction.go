package handlers

import (
	"context"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/s12kuma01/Athena/commands"
	"github.com/s12kuma01/Athena/database/repository"
	"github.com/s12kuma01/Athena/logger"
)

type InteractionHandler struct {
	registry   *commands.Registry
	userRepo   *repository.UserRepository
	guildRepo  *repository.GuildRepository
	logger     *logger.Logger
}

func NewInteractionHandler(
	registry *commands.Registry,
	userRepo *repository.UserRepository,
	guildRepo *repository.GuildRepository,
	logger *logger.Logger,
) *InteractionHandler {
	return &InteractionHandler{
		registry:  registry,
		userRepo:  userRepo,
		guildRepo: guildRepo,
		logger:    logger,
	}
}

func (h *InteractionHandler) OnApplicationCommandInteraction(event *events.ApplicationCommandInteractionCreate) {
	ctx := context.Background()
	
	user := event.User()
	var guildID string
	if guild, ok := event.Guild(); ok {
		guildID = guild.ID.String()
	}

	if err := h.userRepo.UpsertUser(user.ID.String(), user.Username, user.Discriminator); err != nil {
		h.logger.Error("ユーザー情報の更新に失敗しました", "error", err, "user_id", user.ID)
	}

	if guildID != "" {
		if guild, ok := event.Guild(); ok {
			if err := h.guildRepo.UpsertGuild(guildID, guild.Name, "!"); err != nil {
				h.logger.Error("ギルド情報の更新に失敗しました", "error", err, "guild_id", guildID)
			}
		}
	}

	if err := h.registry.ExecuteCommand(ctx, event); err != nil {
		h.logger.Error("コマンドの実行に失敗しました", 
			"error", err, 
			"command", event.Data.CommandName(),
			"user", user.Username,
		)
		
		event.CreateMessage(discord.MessageCreate{
			Content: "コマンドの実行中にエラーが発生しました。",
			Flags:   discord.MessageFlagEphemeral,
		})
		return
	}

	if err := h.userRepo.LogCommandUsage(user.ID.String(), guildID, event.Data.CommandName()); err != nil {
		h.logger.Error("コマンド使用履歴の記録に失敗しました", "error", err)
	}
}