// Package handler implements HTTP handlers for the IP info API
// and the Telegram webhook.
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"ipi/internal/ipinfo"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	ipinfo *ipinfo.Service
}

func New(svc *ipinfo.Service) *Handler {
	return &Handler{ipinfo: svc}
}

func (h *Handler) MyIP(w http.ResponseWriter, r *http.Request) {
	clientIP := middleware.GetClientIP(r.Context())

	slog.Info("MyIP handler: ", "clientIP", clientIP)

	h.lookup(w, r, clientIP)
}

func (h *Handler) IPInfo(w http.ResponseWriter, r *http.Request) {
	ip := chi.URLParam(r, "address")

	slog.Info("IPInfo handler: ", "ip", ip)

	h.lookup(w, r, ip)
}

func (h *Handler) TelegramWebhook(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "TelegramWebhook")
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "error", err)
	}
}

func (h *Handler) lookup(w http.ResponseWriter, r *http.Request, ip string) {
	info, err := h.ipinfo.Lookup(r.Context(), ip)
	if err != nil {
		h.writeLookupError(w, ip, err)
		return
	}
	writeJSON(w, http.StatusOK, info)
}

func (h *Handler) writeLookupError(w http.ResponseWriter, ip string, err error) {
	switch {
	case errors.Is(err, ipinfo.ErrInvalidIP):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid ip address"})
	case errors.Is(err, ipinfo.ErrReservedIP):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ip address is reserved"})
	default:
		slog.Error("ip lookup", "ip", ip, "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "service temporarily unavailable"})
	}
}
