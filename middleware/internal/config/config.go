package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost          string
	DBPort          string
	DBName          string
	DBUser          string
	DBPassword      string
	JWTSecret       string
	AppPort         string
	HospitalAAPIURL string
}

func Load() *Config {

	err := godotenv.Load()
	if err != nil {
		fmt.Println("Warning: .env file not found, using environment variables instead")
	}
	fmt.Println("DB_USER:", os.Getenv("DB_USER"))
	fmt.Println("DB_NAME:", os.Getenv("DB_NAME"))

	return &Config{
		DBHost:          getEnv("DB_HOST", "postgres"),
		DBPort:          getEnv("DB_PORT", "5432"),
		DBName:          getEnv("DB_NAME", "hospital_db"),
		DBUser:          getEnv("DB_USER", "postgres"),
		DBPassword:      getEnv("DB_PASSWORD", "kpsax010747"),
		JWTSecret:       getEnv("JWT_SECRET", "default-secret"),
		AppPort:         getEnv("APP_PORT", "8000"),
		HospitalAAPIURL: getEnv("HOSPITAL_A_API_URL", "http://mock:9001/api/v1"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
