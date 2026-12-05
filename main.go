package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ipi/internal/config"
	"ipi/internal/handler"
	"ipi/internal/ipinfo"
	"ipi/internal/ipwhois"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 15 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
	middlewareTimeout = 10 * time.Second
)

const greetingText = `
Hello, it's IP Info service, just a little pet project!
Api:
- GET /api/v1/ip - info about you external ip address
- GET /api/v1/ip/:ip - info about ip address
`

func setupRouter(h *handler.Handler, isProd bool) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(middlewareTimeout))
	if isProd {
		r.Use(middleware.ClientIPFromHeader("X-Real-IP"))
	} else {
		r.Use(middleware.ClientIPFromRemoteAddr)
	}

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(greetingText))
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/ip", h.MyIP)
		r.Get("/ip/{address}", h.IPInfo)
	})
	r.Post("/webhooks/telegram", h.TelegramWebhook)

	return r
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "error", err)
		os.Exit(1)
	}

	svc := ipinfo.New(ipwhois.New())
	h := handler.New(svc)

	r := setupRouter(h, cfg.IsProduction())

	addr := net.JoinHostPort(cfg.Host, cfg.Port)
	server := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go func() {
		slog.Info("Server started on", "addr", addr)
		listenErr := server.ListenAndServe()
		if listenErr != nil && !errors.Is(listenErr, http.ErrServerClosed) {
			slog.Error("Server not started", "error", listenErr)
			cancel()
		}
	}()

	<-ctx.Done()
	slog.Info("Stopping server...")

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancelShutdown()

	err = server.Shutdown(shutdownCtx)
	if err != nil {
		slog.Error("Stopping server error", "error", err)
	}

	slog.Info("Server stopped")
}
