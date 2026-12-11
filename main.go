package main

import (
	"currency-bot/internal/config"
	"currency-bot/internal/service"
)

func main() {
	// 1. Загружаем настройки из .env
	cfg := config.Configuration()

	// 2. Создаём сервис курсов валют
	service.ReadyEmployee(cfg.Urlapi)
}
