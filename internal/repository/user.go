package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/domaingts/file-server/internal/entity"
)

func StoreUser(ctx context.Context, db *sql.DB, user entity.User) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `
		INSERT INTO users (id, hash_key) VALUES (?, ?)
		ON CONFLICT(id) DO NOTHING`,
		user.ID, user.HashKey)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrAlreadyExists
	}
	return tx.Commit()
}

func GetUser(ctx context.Context, db *sql.DB) (entity.User, error) {
	var user entity.User
	err := db.QueryRowContext(ctx,
		`SELECT id, hash_key, created_at FROM users ORDER BY id DESC LIMIT 1`,
	).Scan(&user.ID, &user.HashKey, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return user, ErrUserNotFound
	}
	return user, err
}
