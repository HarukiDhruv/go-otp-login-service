package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	SendgridAPIKey string
	EmailFrom      string
	RedisAddr      string
	JWTSecret      string
}

var AppConfig Config

func LoadConfig() {

	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	AppConfig = Config{
		SendgridAPIKey: os.Getenv("SENDGRID_API_KEY"),
		EmailFrom:      os.Getenv("EMAIL_FROM"),
		RedisAddr:      os.Getenv("REDIS_ADDR"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
	}
}
