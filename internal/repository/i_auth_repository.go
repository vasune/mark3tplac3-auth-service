package repository

import (
	"context"

	"github.com/google/uuid"
)

type IAuthRepository interface {
	Store(ctx context.Context, userID uuid.UUID, token string) error
	GetByToken(ctx context.Context, token string) (userID uuid.UUID, revoked bool, err error)
	Revoke(ctx context.Context, token string) error
}
