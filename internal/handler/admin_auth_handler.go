package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"tg_coin_game_backend/internal/repository"
)

type AdminLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AdminLoginResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type AdminUser struct {
	ID           uuid.UUID
	Username     string
	PasswordHash string
}

func (srv *Service) AdminLoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var req AdminLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println("AdminLogin Decode:", err)
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	var admin AdminUser
	err := srv.pool.QueryRow(
		context.Background(),
		repository.GetAdminByUsernameQuery(),
		req.Username,
	).Scan(&admin.ID, &admin.Username, &admin.PasswordHash)
	if err != nil {
		log.Println("AdminLogin Query:", err)
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(req.Password)); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	cookie, err := NewAdminCookie(admin.ID, srv.cfg)
	if err != nil {
		log.Println("AdminLogin NewAdminCookie:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, cookie)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AdminLoginResponse{
		Success: true,
		Message: "ok",
	})
}

func (s *Service) adminAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// читаем куку admin_access (имя как в NewAdminCookie)
		admin, err := GetAdminFromCookie(r, "admin_access", s.cfg.AdminJWTKey)
		if err != nil {
			log.Println("adminAuth error:", err)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		// если нужно — можно прокинуть в Context admin.Id
		ctx := context.WithValue(r.Context(), "adminId", admin.Id)
		r = r.WithContext(ctx)

		next(w, r)
	}
}
