package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/xeuxdev/go-blog-api/config"
	"github.com/xeuxdev/go-blog-api/database"
	appMiddleware "github.com/xeuxdev/go-blog-api/internal/middleware"
	"github.com/xeuxdev/go-blog-api/internal/server"
	"go.uber.org/zap"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {

	// logger
	log, err := zap.NewProduction()

	if err != nil {
		return fmt.Errorf("building logger %w", err)
	}

	defer log.Sync()

	// config
	cfg, err := config.LoadConfig()

	if err != nil {
		return fmt.Errorf("Loading config: %w", err)
	}

	log.Info("Configuration loaded", zap.String("PORT", cfg.Server.Port))

	// Root context with cancellation
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Connect to the database
	database.Connect()
	if database.DB != nil {
		defer database.DB.Close()
	}

	// Handlers
	// userHandler := handler.NewChatHandler
	// chatHandler := handler.NewChatHandler(aiService, log)
	// reviewHandler := handler.NewReviewHandler(reviewStore, log)

	// ── Rate limiter ──────────────────────────────────────────────────────────
	rateLimiter := appMiddleware.NewRateLimiter(cfg.Server.RateLimitRequests, cfg.Server.RateLimitWindow, log)

	// ── HTTP server ───────────────────────────────────────────────────────────
	httpHandler := server.New(rateLimiter, cfg.AllowedOrigins, log)

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      httpHandler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start in a goroutine so we can listen for shutdown signals.
	serverErr := make(chan error, 1)
	go func() {
		log.Info("server starting", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Block until we receive a signal or the server errors out.
	select {
	case err := <-serverErr:
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	// Graceful shutdown with a 10-second deadline.
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown failed: %w", err)
	}

	log.Info("server stopped gracefully")

	return nil
}
