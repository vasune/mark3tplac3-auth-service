package main

import (
	"context"
	"fmt"
	"log"
	"mark3tplac3-auth-service/internal/config"
	grpcclient "mark3tplac3-auth-service/internal/grpc/client"
	grpcserver "mark3tplac3-auth-service/internal/grpc/server"
	"mark3tplac3-auth-service/internal/repository"
	"mark3tplac3-auth-service/internal/service"
	"net"

	"github.com/vasune/mark3tplac3-shared/pb/authpb"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Init()

	conStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.PostgresUser, cfg.PostgresPassword, cfg.PostgresHost, cfg.PostgresPort, cfg.PostgresDB,
	)
	db, err := pgxpool.New(context.Background(), conStr)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}
	defer db.Close()

	userServiceClient, err := grpcclient.NewGRPCUserClient(cfg.UserServiceHost, cfg.UserServicePort)
	if err != nil {
		log.Fatal(err)
	}

	authRepo := repository.NewAuthRepository(db)
	authService := service.NewAuthService(userServiceClient, authRepo, cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	authServer := grpcserver.NewAuthServer(authService)

	s := grpc.NewServer()
	authpb.RegisterAuthServiceServer(s, authServer)

	listener, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatal("Failed to listen: ", err)
	}

	log.Println("Auth gRPC server started on port:", cfg.GRPCPort)
	if err := s.Serve(listener); err != nil {
		log.Fatal("Failed to serve:", err)
	}
}
