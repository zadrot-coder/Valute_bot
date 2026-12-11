package main

import (
	"log"

	"currency-bot/internal/config"
	"currency-bot/internal/service"
	"currency-bot/internal/telegram"
)

func main() {
	// 1. Загружаем настройки из .env
	cfg := config.Configuration()

	// 2. Создаём сервис курсов валют
	currencySvc := service.ReadyEmployee(cfg.Urlapi)

	// 3. Создаём Telegram-бота и передаём ему токен и сервис валют
	bot, err := telegram.NewBot(cfg.Tokentg, currencySvc)
	if err != nil {
		log.Fatal("Ошибка создания бота:", err)
	}

	// 4. Запускаем бота
	bot.Start()
}
