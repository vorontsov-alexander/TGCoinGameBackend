package main

import (
	"context"
	"github.com/rs/cors"
	"log"
	"net/http"
	"tg_coin_game_backend/internal/config"
	"tg_coin_game_backend/internal/db"
	"tg_coin_game_backend/internal/handler"
)

func main() {
	cfg := config.Load()

	mux := http.NewServeMux()
	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	srv := handler.NewService(pool, cfg)
	handler.RegisterRoutes(mux, srv)

	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowCredentials: true,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
	}).Handler(mux)

	log.Println("Server running on port", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, corsHandler))
}
