package app

import (
	"time"

	"github.com/Zadigo/authentication/handlers"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (a *App) loadRoutes() {
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(middleware.ClientIPFromRemoteAddr)
	router.Use(Cors)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(60 * time.Second))

	a.loadBaseRoutes(router)
	a.loadAuthRoutes(router)

	a.router = router
}

func (a *App) loadBaseRoutes(r *chi.Mux) {
	baseRoutes := handlers.BaseHandler{}
	r.Get("/health", baseRoutes.Health)
}

func (a *App) loadAuthRoutes(r *chi.Mux) {
	authHandler := handlers.NewAuthenticationHandler(a.ctx)

	r.Post("/login", authHandler.Login)
	r.Post("/verify", authHandler.Verify)
}
