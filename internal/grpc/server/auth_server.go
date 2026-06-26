package grpcserver

import (
	"context"
	"mark3tplac3-auth-service/internal/service"
	"mark3tplac3-auth-service/internal/utils"

	"github.com/vasune/mark3tplac3-shared/pb/authpb"
)

type AuthServer struct {
	authpb.UnimplementedAuthServiceServer
	authService service.IAuthService
}

func NewAuthServer(authService service.IAuthService) authpb.AuthServiceServer {
	return &AuthServer{
		authService: authService,
	}
}
func (s *AuthServer) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.LoginResponse, error) {
	accessToken, refreshToken, err := s.authService.Login(
		ctx,
		req.Email,
		req.Password,
	)
	if err != nil {
		return nil, err
	}

	return &authpb.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthServer) Register(ctx context.Context, req *authpb.RegisterRequest) (*authpb.RegisterResponse, error) {
	accessToken, refreshToken, err := s.authService.Register(
		ctx,
		req.Nickname,
		utils.StrFromPtr(req.FirstName),
		utils.StrFromPtr(req.LastName),
		utils.StrFromPtr(req.DeliveryAddress),
		req.Phone,
		req.Email,
		req.Password,
	)
	if err != nil {
		return nil, err
	}

	return &authpb.RegisterResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthServer) RefreshToken(ctx context.Context, req *authpb.RefreshTokenRequest) (*authpb.RefreshTokenResponse, error) {
	accessToken, err := s.authService.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}

	return &authpb.RefreshTokenResponse{
		AccessToken: accessToken,
	}, err
}

func (s *AuthServer) ValidateToken(ctx context.Context, req *authpb.ValidateTokenRequest) (*authpb.ValidateTokenResponse, error) {
	userID, valid := s.authService.ValidateToken(ctx, req.AccessToken)
	return &authpb.ValidateTokenResponse{Valid: valid, UserId: userID}, nil
}
