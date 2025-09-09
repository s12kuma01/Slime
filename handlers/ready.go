package handlers

import (
	"github.com/disgoorg/disgo/events"
	"github.com/s12kuma01/Athena/logger"
)

type ReadyHandler struct {
	logger *logger.Logger
}

func NewReadyHandler(logger *logger.Logger) *ReadyHandler {
	return &ReadyHandler{
		logger: logger,
	}
}

func (h *ReadyHandler) OnReady(event *events.Ready) {
	h.logger.Info("BOTが正常に起動しました",
		"bot_name", event.User.Username,
		"bot_id", event.User.ID,
		"guilds", len(event.Guilds),
	)

	h.logger.Debug("BOT情報",
		"discriminator", event.User.Discriminator,
		"verified", event.User.Verified,
		"bot", event.User.Bot,
	)
}
