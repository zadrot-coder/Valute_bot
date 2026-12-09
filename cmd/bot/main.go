package main

import (
	"currency-bot/internal/config"
)

func main() {
	cfg := config.Configuration()
	println(cfg.Tokentg)
	println(cfg.Urlapi)
}
