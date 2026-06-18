// cmd/bot/main.go
package main

import (
	"context"
	"log"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"tg_coin_game_backend/internal/bot"
	"tg_coin_game_backend/internal/config"
)

func main() {
	cfg := config.Load()

	// Инициализируем Telegram-бота
	botAPI, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		log.Fatal("NewBotAPI error:", err)
	}
	botAPI.Debug = false
	log.Printf("Authorized on account %s", botAPI.Self.UserName)

	// Подключаемся к БД (те же env, что и у backend'a)
	dsn := "postgres://" + cfg.DBUser + ":" + cfg.DBPass +
		"@" + cfg.DBHost + ":" + cfg.DBPort + "/" + cfg.DBName + "?sslmode=disable"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("pgxpool.New error:", err)
	}
	defer pool.Close()

	// Создаём сервис бота
	svc, err := bot.NewService(cfg, botAPI, pool)
	if err != nil {
		log.Fatal("bot.NewService error:", err)
	}

	// Запускаем long polling
	if err := svc.Run(); err != nil {
		log.Fatal("bot.Run error:", err)
	}
}
