package commands

import (
	"context"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
)

type CommandType int

const (
	SlashCommand CommandType = iota
	MessageCommand
	UserCommand
)

type Command interface {
	Name() string
	Description() string
	Type() CommandType
	Category() string
	Permissions() []discord.Permission
	Options() []discord.ApplicationCommandOption
	Execute(ctx context.Context, event *events.ApplicationCommandInteractionCreate) error
}

type MessageCommandHandler interface {
	HandleMessage(ctx context.Context, event *events.MessageCreate) error
}

type CommandInfo struct {
	Name        string
	Description string
	Type        CommandType
	Category    string
	Permissions []discord.Permission
	Options     []discord.ApplicationCommandOption
	Aliases     []string
	Usage       string
	Examples    []string
}

type CommandContext struct {
	Event   *events.ApplicationCommandInteractionCreate
	Options map[string]*discord.ApplicationCommandInteractionDataOption
	User    discord.User
	Guild   *discord.Guild
	Channel discord.GuildChannel
}

func NewCommandContext(event *events.ApplicationCommandInteractionCreate) *CommandContext {
	ctx := &CommandContext{
		Event:   event,
		Options: make(map[string]*discord.ApplicationCommandInteractionDataOption),
		User:    event.User(),
	}

	if event.Guild() != nil {
		ctx.Guild = event.Guild()
	}

	if event.Channel() != nil {
		if guildChannel, ok := event.Channel().(discord.GuildChannel); ok {
			ctx.Channel = guildChannel
		}
	}

	if slashCommandData := event.SlashCommandInteractionData(); slashCommandData != nil {
		for _, option := range slashCommandData.Options {
			ctx.Options[option.Name] = &option
		}
	}

	return ctx
}

func (ctx *CommandContext) GetStringOption(name string) string {
	if option, exists := ctx.Options[name]; exists {
		return option.String()
	}
	return ""
}

func (ctx *CommandContext) GetIntOption(name string) int {
	if option, exists := ctx.Options[name]; exists {
		return int(option.Int())
	}
	return 0
}

func (ctx *CommandContext) GetBoolOption(name string) bool {
	if option, exists := ctx.Options[name]; exists {
		return option.Bool()
	}
	return false
}

func (ctx *CommandContext) GetUserOption(name string) *discord.User {
	if option, exists := ctx.Options[name]; exists {
		return option.User()
	}
	return nil
}

func (ctx *CommandContext) Reply(content string, ephemeral bool) error {
	return ctx.Event.CreateMessage(discord.MessageCreate{
		Content:   content,
		Flags:     discord.MessageFlagEphemeral.If(ephemeral),
	})
}

func (ctx *CommandContext) ReplyEmbed(embed discord.Embed, ephemeral bool) error {
	return ctx.Event.CreateMessage(discord.MessageCreate{
		Embeds: []discord.Embed{embed},
		Flags:  discord.MessageFlagEphemeral.If(ephemeral),
	})
}