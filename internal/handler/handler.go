// Package handler implements HTTP handlers for the IP info API
// and the Telegram webhook.
package handler

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct{}

func New() *Handler {
	return &Handler{}
}

func (h *Handler) MyIP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "MyIP")
}

func (h *Handler) IPInfo(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "IPInfo: %s", chi.URLParam(r, "address"))
}

func (h *Handler) TelegramWebhook(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "TelegramWebhook")
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}
