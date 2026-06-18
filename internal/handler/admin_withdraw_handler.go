package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"

	"tg_coin_game_backend/internal/repository"
)

type AdminWithdrawListItem struct {
	ID          uuid.UUID `json:"id"`
	Amount      float64   `json:"amount"`
	Status      string    `json:"status"`
	CreatedAt   string    `json:"createdAt"`
	UpdatedAt   string    `json:"updatedAt"`
	CardNumber  string    `json:"cardNumber"`
	BankName    string    `json:"bankName"`
	TelegramID  string    `json:"telegramId"`
	UserID      uuid.UUID `json:"userId"`
	Username    string    `json:"username"`
	Balance     float64   `json:"userBalance"`
	CoinsMerged int       `json:"coinsMerged"`
}

// GET /admin/api/withdraw-requests?status=pending
func (srv *Service) AdminListWithdrawRequestsHandler(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "pending"
	}

	rows, err := srv.pool.Query(
		r.Context(),
		repository.ListWithdrawRequestsByStatusQuery(),
		status,
	)
	if err != nil {
		log.Println("AdminListWithdrawRequests query:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []AdminWithdrawListItem
	for rows.Next() {
		var itm AdminWithdrawListItem
		var created, updated time.Time

		if err := rows.Scan(
			&itm.ID,
			&itm.Amount,
			&itm.Status,
			&created,
			&updated,
			&itm.CardNumber,
			&itm.BankName,
			&itm.TelegramID,
			&itm.UserID,
			&itm.Username,
			&itm.Balance,
			&itm.CoinsMerged,
		); err != nil {
			log.Println("AdminListWithdrawRequests scan:", err)
			continue
		}

		itm.CreatedAt = created.Format(time.RFC3339)
		itm.UpdatedAt = updated.Format(time.RFC3339)

		items = append(items, itm)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

type AdminWithdrawDetail struct {
	Request AdminWithdrawListItem `json:"request"`
	Actions []UserActionDTO       `json:"actions"`
}

// важный момент: в БД сейчас columns:
//
//	id          BIGSERIAL
//	user_id     UUID
//	telegram_id TEXT
//	action_type TEXT
//	details     JSONB
//	created_at  TIMESTAMPTZ
//
// поэтому ID делаем int64, а JSON-колонку details мапим в Meta
type UserActionDTO struct {
	ID        int64           `json:"id"`
	Action    string          `json:"action"` // action_type
	Meta      json.RawMessage `json:"meta"`   // column details
	CreatedAt string          `json:"createdAt"`
}

// GET /admin/api/withdraw-requests/{id}
func (srv *Service) AdminGetWithdrawRequestHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	reqID, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	// 1) детали заявки
	row := srv.pool.QueryRow(
		r.Context(),
		repository.GetWithdrawRequestDetailQuery(),
		reqID,
	)

	var detail AdminWithdrawDetail
	var created, updated, processedAt *time.Time
	var processedBy, rejectReason *string

	if err := row.Scan(
		&detail.Request.ID,
		&detail.Request.Amount,
		&detail.Request.Status,
		&created,
		&updated,
		&detail.Request.CardNumber,
		&detail.Request.BankName,
		&detail.Request.TelegramID,
		&processedBy,
		&processedAt,
		&rejectReason,
		&detail.Request.UserID,
		&detail.Request.Username,
		&detail.Request.Balance,
		&detail.Request.CoinsMerged,
	); err != nil {
		log.Println("AdminGetWithdrawRequest scan:", err)
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	if created != nil {
		detail.Request.CreatedAt = created.Format(time.RFC3339)
	}
	if updated != nil {
		detail.Request.UpdatedAt = updated.Format(time.RFC3339)
	}

	// 2) история действий
	rows, err := srv.pool.Query(
		r.Context(),
		repository.GetUserActionsByUserIDQuery(),
		detail.Request.UserID,
	)
	if err != nil {
		log.Println("AdminGetWithdrawRequest actions query:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var a UserActionDTO
		var t time.Time

		// ВАЖНО: порядок колонок в запросе должен быть ровно:
		//   SELECT id, action_type, details, created_at
		// чтобы Scan соответствовал:
		if err := rows.Scan(&a.ID, &a.Action, &a.Meta, &t); err != nil {
			log.Println("AdminGetWithdrawRequest actions scan:", err)
			continue
		}
		a.CreatedAt = t.Format(time.RFC3339)
		detail.Actions = append(detail.Actions, a)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(detail)
}

type AdminUpdateWithdrawRequest struct {
	Status string `json:"status"` // "approved" или "rejected"
	Reason string `json:"reason"` // при rejected – причина
}

// POST /admin/api/withdraw-requests/{id}/status
func (srv *Service) AdminUpdateWithdrawStatusHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	reqID, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var req AdminUpdateWithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Status != "approved" && req.Status != "rejected" {
		http.Error(w, "invalid status", http.StatusBadRequest)
		return
	}

	admin, err := GetAdminFromCookie(r, "admin_access", srv.cfg.AdminJWTKey)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ctx := r.Context()
	tx, err := srv.pool.Begin(ctx)
	if err != nil {
		http.Error(w, "tx error", 500)
		return
	}
	defer tx.Rollback(ctx)

	// 1️⃣ Получаем заявку
	var (
		userID uuid.UUID
		amount float64
		status string
	)

	err = tx.QueryRow(ctx,
		repository.GetWithdrawForUpdateQuery(),
		reqID,
	).Scan(&reqID, &userID, &amount, &status)
	if err != nil {
		http.Error(w, "not found", 404)
		return
	}

	if status != "pending" {
		http.Error(w, "already processed", 400)
		return
	}

	// 2️⃣ Если approve — списываем баланс
	if req.Status == "approved" {
		var newBalance float64
		err = tx.QueryRow(ctx,
			repository.DecreaseUserBalanceQuery(),
			userID,
			amount,
		).Scan(&newBalance)
		if err != nil {
			http.Error(w, "not enough balance", 400)
			return
		}

		// лог действия
		meta, _ := json.Marshal(map[string]any{
			"amount":     amount,
			"request_id": reqID.String(),
		})

		_, _ = tx.Exec(ctx,
			repository.InsertUserActionQuery(),
			userID,
			"", // telegram_id можно не писать или достать отдельно
			"withdraw_approved",
			meta,
		)
	}

	// 3️⃣ Обновляем статус заявки
	_, err = tx.Exec(ctx,
		repository.UpdateWithdrawStatusQuery(),
		reqID,
		req.Status,
		admin.Id,
		req.Reason,
	)
	if err != nil {
		http.Error(w, "update error", 500)
		return
	}

	if err := tx.Commit(ctx); err != nil {
		http.Error(w, "commit error", 500)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": req.Status,
	})
}
