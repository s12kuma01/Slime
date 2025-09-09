package repository

import (
	"database/sql"
	"time"
)

type User struct {
	ID            string    `db:"id"`
	Username      string    `db:"username"`
	Discriminator string    `db:"discriminator"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *User) error {
	query := `
		INSERT INTO users (id, username, discriminator, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(query, user.ID, user.Username, user.Discriminator, time.Now(), time.Now())
	return err
}

func (r *UserRepository) GetByID(id string) (*User, error) {
	user := &User{}
	query := `SELECT id, username, discriminator, created_at, updated_at FROM users WHERE id = ?`
	
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Discriminator,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	
	return user, err
}

func (r *UserRepository) UpsertUser(id, username, discriminator string) error {
	query := `
		INSERT INTO users (id, username, discriminator, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			username = excluded.username,
			discriminator = excluded.discriminator,
			updated_at = excluded.updated_at
	`
	_, err := r.db.Exec(query, id, username, discriminator, time.Now(), time.Now())
	return err
}

func (r *UserRepository) LogCommandUsage(userID, guildID, commandName string) error {
	query := `
		INSERT INTO command_usage (user_id, guild_id, command_name, executed_at)
		VALUES (?, ?, ?, ?)
	`
	_, err := r.db.Exec(query, userID, guildID, commandName, time.Now())
	return err
}