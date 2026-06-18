package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"log"
	"net/http"
	"tg_coin_game_backend/internal/repository"
)

type CoinsMergedResponse struct {
	UserBalance float64 `json:"UserBalance"`
}
type CoinsMergedRequest struct {
	CoinId int `json:"coinId"`
}

func (srv *Service) GetBalance(w http.ResponseWriter, r *http.Request) {
	body, err := GetInfoFromRequest(r, srv.AccessTokenName, srv.cfg.JWTKey)
	if err != nil {
		log.Println("GetInfoFromCookie error:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var result CoinsMergedResponse
	err = srv.pool.QueryRow(r.Context(), repository.GetUserBalanceQuery(), body.Id).Scan(&result.UserBalance)
	if err != nil {
		log.Printf("GetBalance QueryRow error: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	jsonResult, err := json.Marshal(result)
	if err != nil {
		log.Printf("GetBalance json.Marshal error: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonResult)
}

func (srv *Service) PostCoinMerge(w http.ResponseWriter, r *http.Request) {
	var req CoinsMergedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("PostCoinMerge Decode error: %v", err)
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	body, err := GetInfoFromRequest(r, srv.AccessTokenName, srv.cfg.JWTKey)
	if err != nil {
		log.Println("GetInfoFromCookie error:", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	var amount float64
	amount = 0.001 * float64(req.CoinId+5) //5 is offset

	var NewUserBalance CoinsMergedResponse
	var telegramUserId string
	err = srv.pool.QueryRow(r.Context(), repository.MergeCoinBalanceQuery(), body.Id, amount).Scan(&NewUserBalance.UserBalance, &telegramUserId)
	if err != nil {
		log.Printf("PostCoinMerge QueryRow error: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	userId, _ := uuid.Parse(body.Id)
	_ = srv.LogUserAction(r.Context(), userId, telegramUserId, "Coin merged", map[string]any{
		"amount":  amount,
		"coinId":  req.CoinId,
		"balance": NewUserBalance,
	})

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(NewUserBalance); err != nil {
		log.Printf("PostCoinMerge json.Encode error: %v", err)
	}
}

func (srv *Service) LogUserAction(
	ctx context.Context,
	userID uuid.UUID,
	telegramID string,
	actionType string,
	details any,
) error {
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return fmt.Errorf("LogUserAction: marshal details: %w", err)
	}
	_, err = srv.pool.Exec(ctx,
		repository.InsertUserActionQuery(),
		userID,
		telegramID,
		"withdraw_request",
		detailsJSON, // []byte или string с JSON, pgx сам засунет в jsonb
	)
	if err != nil {
		return fmt.Errorf("LogUserAction: exec query: %w", err)
	}

	return nil
}
