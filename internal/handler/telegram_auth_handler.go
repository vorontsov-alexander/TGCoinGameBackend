package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"net/http"
	"strconv"
	"tg_coin_game_backend/internal/repository"
)

type User struct {
	ID          uuid.UUID
	UserBalance float64
}

type TelegramAuthRequest struct {
	InitData string `json:"initData"`
}

type TelegramAuthResponse struct {
	Token       string  `json:"Token"`
	UserBalance float64 `json:"UserBalance"`
}

type TelegramUser struct {
	ID              int64  `json:"id"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Username        string `json:"username"`
	LanguageCode    string `json:"language_code"`
	AllowsWriteToPM bool   `json:"allows_write_to_pm"`
	PhotoURL        string `json:"photo_url"`
}

func (srv *Service) TelegramAuthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("---- /api/telegram/auth ----")

	var req TelegramAuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		fmt.Println("JSON decode error:", err)
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	fmt.Println("InitData (raw from JSON):", req.InitData)

	initMap, hash, err := ParseInitData(req.InitData)
	if err != nil {
		fmt.Println("ParseInitData error:", err)
		http.Error(w, "invalid initData", http.StatusBadRequest)
		return
	}

	fmt.Println("Parsed initData map:", initMap)
	fmt.Println("Received hash:", hash)

	ok, err := VerifyInitData(initMap, hash, srv.cfg.BotToken)
	if err != nil {
		fmt.Println("VerifyInitData internal error:", err)
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	if !ok {
		fmt.Println("VerifyInitData: hash mismatch")
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	ok, err = CheckAuthDate(initMap, 300)
	if err != nil {
		fmt.Println("CheckAuthDate error:", err)
		http.Error(w, "auth_date invalid", http.StatusUnauthorized)
		return
	}
	if !ok {
		fmt.Println("CheckAuthDate: expired")
		http.Error(w, "auth_date expired", http.StatusUnauthorized)
		return
	}

	userStr, ok := initMap["user"]
	if !ok {
		fmt.Println("user field not found in initMap")
		http.Error(w, "user not found in initData", http.StatusBadRequest)
		return
	}

	var tgUser TelegramUser
	if err := json.Unmarshal([]byte(userStr), &tgUser); err != nil {
		fmt.Println("json.Unmarshal user error:", err)
		http.Error(w, "invalid user field in initData", http.StatusBadRequest)
		return
	}

	tgIDStr := strconv.FormatInt(tgUser.ID, 10)
	username := tgUser.Username

	fmt.Println("Telegram id:", tgIDStr, "username:", username)

	userData, err := srv.findOrCreateUserByTelegram(r.Context(), tgIDStr, username)
	if err != nil {
		fmt.Println("findOrCreateUserByTelegram error:", err)
		http.Error(w, "db error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 7) Выдаём куки + токен
	jwtSvc := GetNewCookies(userData.ID, srv.cfg)
	http.SetCookie(w, jwtSvc.AccessCookie)
	http.SetCookie(w, jwtSvc.RefreshCookie)

	resp := TelegramAuthResponse{
		Token:       jwtSvc.AccessCookie.Value,
		UserBalance: userData.UserBalance,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		fmt.Println("json.Encode error:", err)
	}
	fmt.Println("Auth OK for user:", userData.ID.String())
}

func (srv *Service) findOrCreateUserByTelegram(ctx context.Context, tgID, username string) (*User, error) {
	var user User
	query := repository.FindOrCreateUserByTelegramQuery()
	err := srv.pool.QueryRow(ctx, query, tgID, username).Scan(&user.ID, &user.UserBalance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("no id returned")
		}
		return nil, err
	}
	return &user, nil
}
