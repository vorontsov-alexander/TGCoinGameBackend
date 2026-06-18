package handler

import (
	"fmt"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, srv *Service) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "OK")
	})
	mux.HandleFunc("POST /api/telegram/auth", srv.TelegramAuthHandler)
	mux.HandleFunc("POST /api/coins_merged", srv.PostCoinMerge)
	mux.HandleFunc("GET /api/balance", srv.GetBalance)

	//admins
	mux.HandleFunc("POST /admin/api/login", srv.AdminLoginHandler)
	mux.HandleFunc("GET /admin/api/withdraw-requests", srv.adminAuth(srv.AdminListWithdrawRequestsHandler))
	mux.HandleFunc("GET /admin/api/withdraw-requests/{id}", srv.adminAuth(srv.AdminGetWithdrawRequestHandler))
	mux.HandleFunc("POST /admin/api/withdraw-requests/{id}/status", srv.adminAuth(srv.AdminUpdateWithdrawStatusHandler))
}
