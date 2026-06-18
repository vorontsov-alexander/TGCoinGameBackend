package handler

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"tg_coin_game_backend/internal/config"
)

type Service struct {
	pool             *pgxpool.Pool
	cfg              config.Config
	AccessTokenName  string
	RefreshTokenName string "refresh_token"
}

func NewService(pool *pgxpool.Pool, cfg config.Config) *Service {
	return &Service{
		pool:             pool,
		cfg:              cfg,
		AccessTokenName:  "access_token",
		RefreshTokenName: "refresh_token",
	}
}
