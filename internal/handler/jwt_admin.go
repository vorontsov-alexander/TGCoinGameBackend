package handler

import (
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"net/http"
	"strconv"
	"tg_coin_game_backend/internal/config"
	"time"
)

type AdminJWTBody struct {
	Id string
}

func CreateAdminToken(id uuid.UUID, key []byte, minutes int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":   id.String(),
		"role": "admin",
		"exp":  time.Now().Add(time.Duration(minutes) * time.Minute).Unix(),
	})
	return token.SignedString(key)
}

func GetAdminFromCookie(r *http.Request, cookieName string, key string) (*AdminJWTBody, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return nil, fmt.Errorf("admin cookie not found: %w", err)
	}

	tokenStr := cookie.Value
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(key), nil
	})
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid admin token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid admin claims")
	}

	id, ok := claims["id"].(string)
	if !ok {
		return nil, fmt.Errorf("no id in admin token")
	}

	return &AdminJWTBody{Id: id}, nil
}

func NewAdminCookie(adminID uuid.UUID, cfg config.Config) (*http.Cookie, error) {
	minutes, err := strconv.Atoi(cfg.AdminJWTExpires)
	if err != nil {
		return nil, err
	}
	token, err := CreateAdminToken(adminID, []byte(cfg.AdminJWTKey), minutes)
	if err != nil {
		return nil, err
	}

	cookie := &http.Cookie{
		Name:     "admin_access",
		Value:    token,
		Path:     "/admin",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(time.Duration(minutes) * time.Minute),
	}
	return cookie, nil
}
