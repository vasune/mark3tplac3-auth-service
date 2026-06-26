package service

import "context"

type IAuthService interface {
	Login(ctx context.Context, email, password string) (string, string, error)
	Register(
		ctx context.Context,
		nickname, firstName, lastName, deliveryAddress, phone, email, password string,
	) (string, string, error)
	RefreshToken(ctx context.Context, token string) (string, error)
	ValidateToken(ctx context.Context, accessToken string) (userID string, valid bool)
	Revoke(ctx context.Context, token string) error
}
