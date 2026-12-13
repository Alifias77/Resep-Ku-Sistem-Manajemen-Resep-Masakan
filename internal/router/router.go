package router

import (
	"database/sql"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"resepku/internal/config"
	"resepku/internal/handler"
	"resepku/internal/middleware"
	"resepku/internal/repository"
	"resepku/internal/response"
	"resepku/internal/service"
)

// New configures the chi router, middleware, and API v1 routes.
func New(db *sql.DB, cfg *config.Config) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "route not found")
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusMethodNotAllowed, "method not allowed")
	})

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiresHours)
	authHandler := handler.NewAuthHandler(authService)

	r.Route("/api/v1", func(api chi.Router) {
		api.Get("/health", healthHandler(db))

		api.Route("/auth", func(auth chi.Router) {
			auth.Post("/register", authHandler.Register)
			auth.Post("/login", authHandler.Login)
		})

		api.Group(func(protected chi.Router) {
			protected.Use(middleware.Auth(cfg.JWTSecret))
			// Protected endpoints (categories, recipes, ingredients, steps, favorites)
			// will be registered here in Stages 3-6.
		})
	})

	return r
}

func healthHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := db.PingContext(r.Context()); err != nil {
			response.InternalError(w, err)
			return
		}

		response.Success(w, http.StatusOK, "server is healthy", map[string]string{
			"status":   "ok",
			"database": "connected",
		})
	}
}
