package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	GRPCPort         string
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string
	PostgresPort     string
	PostgresHost     string
	JWTSecret        string
	UserServiceHost  string
	UserServicePort  string
	AccessTokenTTL   int
	RefreshTokenTTL  int
}

func Init() Config {
	godotenv.Load()
	return Config{
		GRPCPort:         os.Getenv("GRPC_PORT"),
		PostgresDB:       os.Getenv("POSTGRES_DB"),
		PostgresUser:     os.Getenv("POSTGRES_USER"),
		PostgresPassword: os.Getenv("POSTGRES_PASSWORD"),
		PostgresHost:     os.Getenv("POSTGRES_HOST"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		UserServiceHost:  os.Getenv("USER_SERVICE_HOST"),
		UserServicePort:  os.Getenv("USER_SERVICE_PORT"),
		AccessTokenTTL:   getEnvAsInt("ACCESS_TOKEN_TTL", 14),
		RefreshTokenTTL:  getEnvAsInt("REFRESH_TOKEN_TTL", 30),
	}
}

func getEnvAsInt(key string, defaultVal int) int {
	val := os.Getenv(key)
	if val == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(val)
	if err != nil {
		return defaultVal
	}
	return i
}
