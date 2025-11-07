package routes

import (
	"github.com/bayusetiawan1948/belajar-go-chi/module"
	"github.com/go-chi/chi/v5"
)

func RegisterAuthRoutes(r chi.Router, h *module.ModuleAuth) {
	r.Route("/", func(r chi.Router) {
		r.Post("/login", h.Handler.Login)
		r.Post("/refresh", h.Handler.Refresh)
		r.Post("/logout", h.Handler.Logout)
	})
}
