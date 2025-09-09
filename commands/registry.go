package commands

import (
	"context"
	"fmt"
	"sync"

	"github.com/disgoorg/disgo/events"
	"github.com/s12kuma01/Athena/logger"
)

type Registry struct {
	commands map[string]Command
	logger   *logger.Logger
	mu       sync.RWMutex
}

func NewRegistry(logger *logger.Logger) *Registry {
	return &Registry{
		commands: make(map[string]Command),
		logger:   logger,
	}
}

func (r *Registry) Register(command Command) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := command.Name()
	if name == "" {
		return fmt.Errorf("コマンド名が空です")
	}

	if _, exists := r.commands[name]; exists {
		return fmt.Errorf("コマンド '%s' は既に登録されています", name)
	}

	r.commands[name] = command
	r.logger.Info("コマンドを登録しました", "command", name, "type", command.Type(), "category", command.Category())
	return nil
}

func (r *Registry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.commands, name)
	r.logger.Info("コマンドを削除しました", "command", name)
}

func (r *Registry) GetCommand(name string) (Command, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	command, exists := r.commands[name]
	return command, exists
}

func (r *Registry) GetAllCommands() []Command {
	r.mu.RLock()
	defer r.mu.RUnlock()

	commands := make([]Command, 0, len(r.commands))
	for _, command := range r.commands {
		commands = append(commands, command)
	}
	return commands
}

func (r *Registry) GetCommandsByCategory(category string) []Command {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var commands []Command
	for _, command := range r.commands {
		if command.Category() == category {
			commands = append(commands, command)
		}
	}
	return commands
}

func (r *Registry) GetCommandNames() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.commands))
	for name := range r.commands {
		names = append(names, name)
	}
	return names
}

func (r *Registry) ExecuteCommand(ctx context.Context, event *events.ApplicationCommandInteractionCreate) error {
	commandName := event.Data.CommandName()
	
	command, exists := r.GetCommand(commandName)
	if !exists {
		r.logger.Warn("存在しないコマンドが実行されました", "command", commandName)
		return fmt.Errorf("コマンド '%s' が見つかりません", commandName)
	}

	r.logger.Info("コマンドを実行中", 
		"command", commandName, 
		"user", event.User().Username, 
		"guild", getGuildName(event),
	)

	if err := command.Execute(ctx, event); err != nil {
		r.logger.Error("コマンドの実行でエラーが発生しました", 
			"command", commandName, 
			"error", err,
		)
		return err
	}

	r.logger.Debug("コマンドの実行が完了しました", "command", commandName)
	return nil
}

func getGuildName(event *events.ApplicationCommandInteractionCreate) string {
	if guild, ok := event.Guild(); ok {
		return guild.Name
	}
	return "DM"
}