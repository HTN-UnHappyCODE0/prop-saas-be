package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct { // struct là tập hợp các biến có kiểu dữ liệu
	ServerPort           string
	Environment          string
	DatabaseURL          string
	DBMaxConns           int32
	DBMinConns           int32
	JWTSecret            string
	JWTExpireHours       int
	BankID               string
	BankAccountNo        string
	BankAccountName      string
	PaymentWebhookSecret string
}

func LoadConfig() (*Config, error) {
	// Try loading .env file (ignore error if not present in production)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	serverPort := getEnv("SERVER_PORT", "8080")
	environment := getEnv("ENVIRONMENT", "development")
	dbURL := getEnv("DATABASE_URL", "")
	jwtSecret := getEnv("JWT_SECRET", "")

	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	maxConns, _ := strconv.Atoi(getEnv("DB_MAX_CONNS", "25"))
	minConns, _ := strconv.Atoi(getEnv("DB_MIN_CONNS", "5"))
	expireHours, _ := strconv.Atoi(getEnv("JWT_EXPIRE_HOURS", "24"))

	bankID := getEnv("BANK_ID", "MB")
	bankAccountNo := getEnv("BANK_ACCOUNT_NO", "0987654321")
	bankAccountName := getEnv("BANK_ACCOUNT_NAME", "CHU NHA SAAS")
	webhookSecret := getEnv("PAYMENT_WEBHOOK_SECRET", "secret_webhook_key")

	return &Config{
		ServerPort:           serverPort,
		Environment:          environment,
		DatabaseURL:          dbURL,
		DBMaxConns:           int32(maxConns),
		DBMinConns:           int32(minConns),
		JWTSecret:            jwtSecret,
		JWTExpireHours:       expireHours,
		BankID:               bankID,
		BankAccountNo:        bankAccountNo,
		BankAccountName:      bankAccountName,
		PaymentWebhookSecret: webhookSecret,
	}, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}
