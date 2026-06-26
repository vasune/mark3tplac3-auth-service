package service

import (
	"context"
	"errors"
	"fmt"
	authjwt "mark3tplac3-auth-service/internal/jwt"
	"mark3tplac3-auth-service/internal/repository"

	"github.com/vasune/mark3tplac3-shared/pb/userpb"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"
)

type UserServiceClient interface {
	GetUserByEmail(
		ctx context.Context,
		req *userpb.GetUserByEmailRequest,
		opts ...grpc.CallOption,
	) (*userpb.GetUserByEmailResponse, error)

	CreateUser(
		ctx context.Context,
		req *userpb.CreateUserRequest,
		opts ...grpc.CallOption,
	) (*userpb.CreateUserResponse, error)
}

type AuthService struct {
	userServiceClient UserServiceClient
	authRepo          repository.IAuthRepository
	jwtSecret         string
	accessTTL         int
	refreshTTL        int
}

func NewAuthService(
	userServiceClient UserServiceClient,
	authRepo repository.IAuthRepository,
	jwtSecret string,
	accessTTL int,
	refreshTTL int,
) *AuthService {
	return &AuthService{
		userServiceClient: userServiceClient,
		authRepo:          authRepo,
		jwtSecret:         jwtSecret,
		accessTTL:         accessTTL,
		refreshTTL:        refreshTTL,
	}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	resp, err := s.userServiceClient.GetUserByEmail(ctx, &userpb.GetUserByEmailRequest{Email: email})
	if err != nil {
		return "", "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(resp.PasswordHash), []byte(password)); err != nil {
		if err == bcrypt.ErrMismatchedHashAndPassword {
			return "", "", fmt.Errorf("Wrong credentials")
		}
		return "", "", err
	}

	accessToken, err := authjwt.GenerateAccessToken(resp.User.Id, s.jwtSecret, s.accessTTL)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := authjwt.GenerateRefreshToken(s.jwtSecret, s.refreshTTL)
	if err != nil {
		return "", "", err
	}

	userID, err := uuid.Parse(resp.User.Id)
	if err != nil {
		return "", "", err
	}

	if err := s.authRepo.Store(ctx, userID, refreshToken); err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) Register(
	ctx context.Context,
	nickname, firstName, lastName, deliveryAddress, phone, email, password string,
) (string, string, error) {
	resp, err := s.userServiceClient.CreateUser(ctx, &userpb.CreateUserRequest{
		Nickname:        nickname,
		FirstName:       &firstName,
		LastName:        &lastName,
		DeliveryAddress: &deliveryAddress,
		Phone:           phone,
		Email:           email,
		Password:        password,
	})
	if err != nil {
		return "", "", err
	}

	accessToken, err := authjwt.GenerateAccessToken(resp.User.Id, s.jwtSecret, s.accessTTL)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := authjwt.GenerateRefreshToken(s.jwtSecret, s.refreshTTL)
	if err != nil {
		return "", "", err
	}

	userID, err := uuid.Parse(resp.User.Id)
	if err != nil {
		return "", "", err
	}
	if err := s.authRepo.Store(ctx, userID, refreshToken); err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, token string) (string, error) {
	if err := authjwt.ValidateRefreshToken(token, s.jwtSecret); err != nil {
		return "", err
	}

	userID, revoked, err := s.authRepo.GetByToken(ctx, token)
	if err != nil {
		return "", errors.New("refresh token not found")
	}
	if revoked {
		return "", errors.New("refresh token revoked")
	}

	newAccessToken, err := authjwt.GenerateAccessToken(userID.String(), s.jwtSecret, s.accessTTL)
	if err != nil {
		return "", err
	}
	return newAccessToken, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, accessToken string) (userID string, valid bool) {
	userID, err := authjwt.ValidateAccessToken(accessToken, s.jwtSecret)
	if err != nil {
		return "", false
	}
	return userID, true
}

func (s *AuthService) Revoke(ctx context.Context, token string) error {
	return s.authRepo.Revoke(ctx, token)
}
