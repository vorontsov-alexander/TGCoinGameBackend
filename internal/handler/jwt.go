package handler

import (
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"log"
	"net/http"
	"strconv"
	"strings"
	"tg_coin_game_backend/internal/config"
	"time"
)

type JWTService struct {
	AccessCookie  *http.Cookie
	RefreshCookie *http.Cookie
	Error         error
}

type JWTBody struct {
	Id string
}

func GetInfoFromCookie(r *http.Request, cookieName string, JWTKey string) (*JWTBody, error) {
	token, err := GetTokenFromCookie(r, cookieName)
	if err != nil {
		return nil, err
	}
	claims, err := DecodeJWT(token, JWTKey)
	if err != nil {
		return nil, err
	}

	return &JWTBody{
		Id: claims["id"].(string),
	}, nil
}

func GetInfoFromRequest(r *http.Request, cookieName, jwtKey string) (*JWTBody, error) {
	// 1) Пытаемся взять токен из куки
	if token, err := GetTokenFromCookie(r, cookieName); err == nil && token != "" {
		return getInfoFromToken(token, jwtKey)
	}

	// 2) Пытаемся взять из Authorization: Bearer ...
	authHeader := r.Header.Get("Authorization")
	if strings.HasPrefix(authHeader, "Bearer ") {
		token := strings.TrimPrefix(authHeader, "Bearer ")
		token = strings.TrimSpace(token)
		if token != "" {
			return getInfoFromToken(token, jwtKey)
		}
	}

	return nil, fmt.Errorf("no token found (cookie %s or Authorization header)", cookieName)
}

func getInfoFromToken(token, jwtKey string) (*JWTBody, error) {
	claims, err := DecodeJWT(token, jwtKey)
	if err != nil {
		return nil, err
	}
	idStr, ok := claims["id"].(string)
	if !ok {
		return nil, fmt.Errorf("id in token is not string")
	}
	return &JWTBody{Id: idStr}, nil
}

func GetTokenFromCookie(r *http.Request, cookieName string) (string, error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			return "", fmt.Errorf("cookie %s не найден", cookieName)
		}
		return "", fmt.Errorf("ошибка при получении cookie: %w", err)
	}

	return cookie.Value, nil
}

func DecodeJWT(tokenString string, key string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(key), nil
	})

	if err != nil {
		return nil, fmt.Errorf("ошибка при разборе токена: %w, token %d,token after Parse %s", err, tokenString, token)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("недействительный токен")
	}

	return claims, nil
}

func GetNewCookies(id uuid.UUID, config config.Config) (jwtService *JWTService) {
	AccessCookie, RefreshCookie, err := createTokens(id, config)
	return &JWTService{
		AccessCookie:  AccessCookie,
		RefreshCookie: RefreshCookie,
		Error:         err,
	}
}

func createTokens(id uuid.UUID, config config.Config) (*http.Cookie, *http.Cookie, error) {
	token, err := createToken(id, []byte(config.JWTKey))
	if err != nil {
		log.Println("Create Token Error: " + err.Error())
		return nil, nil, err
	}

	refreshToken, err := createToken(id, []byte(config.JWTRefreshKey))
	if err != nil {
		log.Println("Create Token Error: " + err.Error())
		return nil, nil, err
	}

	JWTAccessTime, err := strconv.Atoi(config.JWTAccessTime)
	if err != nil {
		return nil, nil, err
	}

	JWTRefreshTime, err := strconv.Atoi(config.JWTRefreshTime)
	if err != nil {
		return nil, nil, err
	}

	accessCookie := &http.Cookie{
		Name:     "access_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // True в проде (Https)
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(time.Duration(JWTAccessTime) * time.Minute),
	}

	refreshCookie := &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/refresh",
		HttpOnly: true,
		Secure:   false, // True в проде (Https)
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(time.Duration(JWTRefreshTime) * time.Hour * 24),
	}
	return accessCookie, refreshCookie, nil
}

func createToken(id uuid.UUID, key []byte) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id": id,
	})
	return token.SignedString(key)
}
