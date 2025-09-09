package di

import (
	"database/sql"

	"github.com/google/wire"
	"github.com/user/athena/bot"
	"github.com/user/athena/commands"
	"github.com/user/athena/commands/ping"
	"github.com/user/athena/config"
	"github.com/user/athena/database"
	"github.com/user/athena/database/repository"
	"github.com/user/athena/handlers"
	"github.com/user/athena/logger"
)

func ProvideConfig(configPath string) (*config.Config, error) {
	return config.LoadConfig(configPath)
}

func ProvideLogger(cfg *config.Config) (*logger.Logger, error) {
	return logger.New(cfg.Logging.Level, cfg.Logging.File)
}

func ProvideDatabase(cfg *config.Config) (*database.DB, error) {
	return database.NewSQLiteDB(cfg.Database.Path)
}

func ProvideUserRepository(db *database.DB) *repository.UserRepository {
	return repository.NewUserRepository(db.DB)
}

func ProvideGuildRepository(db *database.DB) *repository.GuildRepository {
	return repository.NewGuildRepository(db.DB)
}

func ProvideCommandRegistry(logger *logger.Logger) *commands.Registry {
	return commands.NewRegistry(logger)
}

func ProvidePingCommand() commands.Command {
	return ping.New()
}

func ProvideReadyHandler(logger *logger.Logger) *handlers.ReadyHandler {
	return handlers.NewReadyHandler(logger)
}

func ProvideMessageHandler(
	cfg *config.Config,
	userRepo *repository.UserRepository,
	guildRepo *repository.GuildRepository,
	logger *logger.Logger,
) *handlers.MessageHandler {
	return handlers.NewMessageHandler(cfg, userRepo, guildRepo, logger)
}

func ProvideInteractionHandler(
	registry *commands.Registry,
	userRepo *repository.UserRepository,
	guildRepo *repository.GuildRepository,
	logger *logger.Logger,
) *handlers.InteractionHandler {
	return handlers.NewInteractionHandler(registry, userRepo, guildRepo, logger)
}

func ProvideBot(
	cfg *config.Config,
	registry *commands.Registry,
	readyHandler *handlers.ReadyHandler,
	messageHandler *handlers.MessageHandler,
	interactionHandler *handlers.InteractionHandler,
	logger *logger.Logger,
	db *database.DB,
	pingCmd commands.Command,
) (*bot.Bot, func(), error) {
	registry.Register(pingCmd)
	
	if err := db.RunMigrations(); err != nil {
		return nil, nil, err
	}
	
	botInstance := bot.New(cfg, registry, readyHandler, messageHandler, interactionHandler, logger)
	
	cleanup := func() {
		db.Close()
	}
	
	return botInstance, cleanup, nil
}

var ConfigSet = wire.NewSet(
	ProvideConfig,
	ProvideLogger,
)

var DatabaseSet = wire.NewSet(
	ProvideDatabase,
	ProvideUserRepository,
	ProvideGuildRepository,
)

var CommandSet = wire.NewSet(
	ProvideCommandRegistry,
	ProvidePingCommand,
)

var HandlerSet = wire.NewSet(
	ProvideReadyHandler,
	ProvideMessageHandler,
	ProvideInteractionHandler,
)

var BotSet = wire.NewSet(
	ProvideBot,
)