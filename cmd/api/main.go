package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/aKrhn/shrinkr/internal/config"
	"github.com/aKrhn/shrinkr/internal/handler"
	"github.com/aKrhn/shrinkr/internal/repository/postgres"
	redisrepo "github.com/aKrhn/shrinkr/internal/repository/redis"
	"github.com/aKrhn/shrinkr/internal/router"
	"github.com/aKrhn/shrinkr/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// PostgreSQL
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		logger.Error("failed to ping database", "error", err)
		os.Exit(1)
	}
	logger.Info("connected to database")

	// Redis
	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		logger.Warn("redis not available, caching disabled", "error", err)
	} else {
		logger.Info("connected to redis")
	}

	// Repositories
	urlRepo := postgres.NewURLRepository(pool)
	userRepo := postgres.NewUserRepository(pool)
	cache := redisrepo.NewCacheRepository(rdb)

	// Services
	urlService := service.NewURLService(urlRepo, cache, logger)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiration, logger)

	// Handlers
	urlHandler := handler.NewURLHandler(urlService)
	authHandler := handler.NewAuthHandler(authService)
	healthHandler := handler.NewHealthHandler(pool, rdb)

	// Router
	r := router.New(urlHandler, authHandler, healthHandler, authService, logger)

	// Server with graceful shutdown
	srv := &http.Server{
		Addr:         cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("server starting", "addr", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	logger.Info("shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}

	logger.Info("server stopped")
}
