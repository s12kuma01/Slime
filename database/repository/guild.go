package repository

import (
	"database/sql"
	"time"
)

type Guild struct {
	ID        string    `db:"id"`
	Name      string    `db:"name"`
	Prefix    string    `db:"prefix"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

type GuildRepository struct {
	db *sql.DB
}

func NewGuildRepository(db *sql.DB) *GuildRepository {
	return &GuildRepository{db: db}
}

func (r *GuildRepository) Create(guild *Guild) error {
	query := `
		INSERT INTO guilds (id, name, prefix, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(query, guild.ID, guild.Name, guild.Prefix, time.Now(), time.Now())
	return err
}

func (r *GuildRepository) GetByID(id string) (*Guild, error) {
	guild := &Guild{}
	query := `SELECT id, name, prefix, created_at, updated_at FROM guilds WHERE id = ?`
	
	err := r.db.QueryRow(query, id).Scan(
		&guild.ID,
		&guild.Name,
		&guild.Prefix,
		&guild.CreatedAt,
		&guild.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	
	return guild, err
}

func (r *GuildRepository) UpdatePrefix(id, prefix string) error {
	query := `UPDATE guilds SET prefix = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.Exec(query, prefix, time.Now(), id)
	return err
}

func (r *GuildRepository) UpsertGuild(id, name, prefix string) error {
	query := `
		INSERT INTO guilds (id, name, prefix, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			updated_at = excluded.updated_at
	`
	_, err := r.db.Exec(query, id, name, prefix, time.Now(), time.Now())
	return err
}