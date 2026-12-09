package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr string
	MinIO    MinIOConfig
    ViteFrontendURL string
}

type MinIOConfig struct {
	Endpoint    string
	AccessKey   string
	SecretKey   string
	Bucket      string
	UseSSL      bool
	CreateBucket bool
}

func Load() (*Config, error) {
	// Load .env file. Environment variables can also be supplied externally.
	if err := godotenv.Load(); err != nil {
		if _, statErr := os.Stat(".env"); statErr == nil {
			return nil, fmt.Errorf("load .env: %w", err)
		}
	}

	httpAddr := getEnv("HTTP_ADDR", ":8080")

    ViteFrontendURL := os.Getenv("VITE_FRONTEND_URL")
    if ViteFrontendURL == "" {
        return nil, fmt.Errorf("FRONTEND_URL is required")
    }

	endpoint, err := getRequiredEnv("MINIO_ENDPOINT")
	if err != nil {
		return nil, err
	}

	accessKey, err := getRequiredEnv("MINIO_ACCESS_KEY")
	if err != nil {
		return nil, err
	}

	secretKey, err := getRequiredEnv("MINIO_SECRET_KEY")
	if err != nil {
		return nil, err
	}

	bucket, err := getRequiredEnv("MINIO_BUCKET")
	if err != nil {
		return nil, err
	}

	useSSL, err := getBoolEnv("MINIO_USE_SSL", false)
	if err != nil {
		return nil, err
	}

	createBucket, err := getBoolEnv("MINIO_CREATE_BUCKET", false)
	if err != nil {
		return nil, err
	}

	return &Config{
		HTTPAddr: httpAddr,
        ViteFrontendURL: ViteFrontendURL,
		MinIO: MinIOConfig{
			Endpoint:     endpoint,
			AccessKey:    accessKey,
			SecretKey:    secretKey,
			Bucket:       bucket,
			UseSSL:       useSSL,
			CreateBucket: createBucket,
		},
	}, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getRequiredEnv(key string) (string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", fmt.Errorf("required environment variable %s is not set", key)
	}
	return value, nil
}

func getBoolEnv(key string, fallback bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid boolean value for %s: %w", key, err)
	}

	return parsed, nil
}