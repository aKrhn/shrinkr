package router

import (
	"log/slog"
	"net/http"

	"github.com/aKrhn/shrinkr/internal/handler"
	"github.com/aKrhn/shrinkr/internal/handler/middleware"
	"github.com/aKrhn/shrinkr/internal/service"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func New(
	urlHandler *handler.URLHandler,
	authHandler *handler.AuthHandler,
	healthHandler *handler.HealthHandler,
	authService *service.AuthService,
	logger *slog.Logger,
) http.Handler {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.Logging(logger))
	r.Use(chimw.Recoverer)
	r.Use(middleware.CORS)

	rateLimiter := middleware.NewRateLimiter(100)
	r.Use(rateLimiter.Handler)

	// Public routes
	r.Get("/health", healthHandler.Health)
	r.Get("/{shortCode}", urlHandler.Redirect)

	// Auth routes
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	// Protected routes
	r.Route("/api/v1/urls", func(r chi.Router) {
		r.Use(middleware.JWTAuth(authService))
		r.Post("/", urlHandler.Create)
		r.Get("/", urlHandler.List)
		r.Get("/{id}", urlHandler.Get)
		r.Put("/{id}", urlHandler.Update)
		r.Delete("/{id}", urlHandler.Delete)
		r.Get("/{id}/stats", urlHandler.Stats)
	})

	return r
}
