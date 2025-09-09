package handlers

import (
	"context"
	"strings"

	"github.com/disgoorg/disgo/events"
	"github.com/user/athena/config"
	"github.com/user/athena/database/repository"
	"github.com/user/athena/logger"
)

type MessageHandler struct {
	config    *config.Config
	userRepo  *repository.UserRepository
	guildRepo *repository.GuildRepository
	logger    *logger.Logger
}

func NewMessageHandler(
	config *config.Config,
	userRepo *repository.UserRepository,
	guildRepo *repository.GuildRepository,
	logger *logger.Logger,
) *MessageHandler {
	return &MessageHandler{
		config:    config,
		userRepo:  userRepo,
		guildRepo: guildRepo,
		logger:    logger,
	}
}

func (h *MessageHandler) OnMessageCreate(event *events.MessageCreate) {
	if event.Message.Author.Bot {
		return
	}

	ctx := context.Background()
	user := event.Message.Author
	
	if err := h.userRepo.UpsertUser(user.ID.String(), user.Username, user.Discriminator); err != nil {
		h.logger.Error("ユーザー情報の更新に失敗しました", "error", err, "user_id", user.ID)
	}

	if event.GuildID != nil {
		guildID := event.GuildID.String()
		guild := event.Guild()
		if guild != nil {
			if err := h.guildRepo.UpsertGuild(guildID, guild.Name, h.config.Bot.Prefix); err != nil {
				h.logger.Error("ギルド情報の更新に失敗しました", "error", err, "guild_id", guildID)
			}
		}
	}

	prefix := h.config.Bot.Prefix
	if event.GuildID != nil {
		if guildData, err := h.guildRepo.GetByID(event.GuildID.String()); err == nil && guildData != nil {
			prefix = guildData.Prefix
		}
	}

	if !strings.HasPrefix(event.Message.Content, prefix) {
		return
	}

	h.logger.Debug("メッセージコマンドを検出しました", 
		"content", event.Message.Content,
		"user", user.Username,
		"guild", getGuildNameFromMessage(event),
	)
}

func getGuildNameFromMessage(event *events.MessageCreate) string {
	if event.Guild() != nil {
		return event.Guild().Name
	}
	return "DM"
}