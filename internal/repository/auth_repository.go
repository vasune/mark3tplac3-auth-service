package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) Store(ctx context.Context, userID uuid.UUID, token string) error {
	query := `INSERT INTO refresh_tokens (user_id, token) VALUES ($1, $2)`
	_, err := r.db.Exec(ctx, query, userID, token)
	return err
}

func (r *AuthRepository) GetByToken(ctx context.Context, token string) (userID uuid.UUID, revoked bool, err error) {
	query := `SELECT user_id, revoked FROM refresh_tokens WHERE token = $1`
	err = r.db.QueryRow(ctx, query, token).Scan(&userID, &revoked)
	if err != nil {
		return uuid.Nil, false, errors.New("refresh token not found")
	}
	return
}

func (r *AuthRepository) Revoke(ctx context.Context, token string) error {
	query := `UPDATE refresh_tokens SET revoked = true WHERE token = $1`
	_, err := r.db.Exec(ctx, query, token)
	return err
} // logout будет
