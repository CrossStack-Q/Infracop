package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv  string
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	JWTSecret string
	JWTExpHrs int
}

var C *Config

func Load() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	jwtExp, _ := strconv.Atoi(getEnv("JWT_EXP_HOURS", "24"))

	C = &Config{
		AppEnv:  getEnv("APP_ENV", "dev"),
		AppPort: getEnv("APP_PORT", "8080"),
		DBHost:  getEnv("DB_HOST", "localhost"),

		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "infracop-user"),
		DBPassword: getEnv("DB_PASSWORD", "password"),
		DBName:     getEnv("DB_NAME", "infracop"),
		JWTSecret:  getEnv("JWT_SECRET", ""),
		JWTExpHrs:  jwtExp,
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func (c *Config) GetJWTSecret() string {
	return c.JWTSecret
}

func (c *Config) GetJWTExpiryHours() int {
	return c.JWTExpHrs
}
