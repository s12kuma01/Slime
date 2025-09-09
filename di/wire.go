//go:build wireinject
// +build wireinject

package di

import (
	"github.com/google/wire"
	"github.com/s12kuma01/Athena/bot"
	"github.com/s12kuma01/Athena/commands"
	"github.com/s12kuma01/Athena/commands/ping"
)

func InitializeBot(configPath string) (*bot.Bot, func(), error) {
	wire.Build(
		ConfigSet,
		DatabaseSet,
		CommandSet,
		HandlerSet,
		BotSet,
		wire.Bind(new(commands.Command), new(*ping.PingCommand)),
	)
	return nil, nil, nil
}