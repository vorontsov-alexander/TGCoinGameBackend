package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	Port             string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPass           string
	DBName           string
	JWTKey           string
	JWTRefreshKey    string
	JWTAccessTime    string
	JWTRefreshTime   string
	BotToken         string
	InviteCodeLength int
	InviteCodeRunes  []rune
	AdminJWTKey      string `env:"ADMIN_JWT_SECRET"`
	AdminJWTExpires  string `env:"ADMIN_JWT_EXPIRES"`
}

func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port:             getEnv("PORT", "8080"),
		DBHost:           getEnv("DB_HOST", "localhost"),
		DBPort:           getEnv("DB_PORT", "5433"),
		DBUser:           getEnv("DB_USER", ""),
		DBPass:           getEnv("DB_PASSWORD", ""),
		DBName:           getEnv("DB_NAME", ""),
		JWTKey:           getEnv("JWT_SECRET", ""),
		JWTRefreshKey:    getEnv("JWT_SECRET_REFRESH", ""),
		JWTAccessTime:    getEnv("JWT_ACCESS_EXPIRES", ""),
		JWTRefreshTime:   getEnv("JWT_REFRESH_EXPIRES", ""),
		BotToken:         getEnv("BOT_TOKEN", ""),
		InviteCodeLength: 10,
		InviteCodeRunes:  []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"),
		AdminJWTKey:      getEnv("ADMIN_JWT_SECRET", ""),
		AdminJWTExpires:  getEnv("ADMIN_JWT_EXPIRES", ""),
	}
}

func getEnv(key, fallback string) string {
	log.Println(key)
	if val, ok := os.LookupEnv(key); ok {
		log.Println(val)
		return val
	}
	return fallback
}
