package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Tokentg string
	Urlapi  string
}

func Configuration() *Config {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Не удалось найти .env в файле config.go")
	}

	token_tg := os.Getenv("TELEGRAM_TOKEN_BOT")
	url_api := os.Getenv("CURRENCY_API_URL")

	if token_tg == "" {
		log.Fatal("Не удалось найти токен")
	}

	if url_api == "" {
		log.Fatal("Не удалось найти URL")
	}

	return &Config{
		Tokentg: token_tg, Urlapi: url_api,
	}
}
