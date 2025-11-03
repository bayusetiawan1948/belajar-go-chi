package routes

import (
	"github.com/bayusetiawan1948/belajar-go-chi/module"
	"github.com/go-chi/chi/v5"
)

func RegisterBookRoutes(r chi.Router, h *module.ModuleBook) {
	r.Route("/books", func(r chi.Router) {
		r.Post("/", h.Handler.CreateBook)
		r.Delete("/{id}", h.Handler.DeleteBook)
		r.Get("/", h.Handler.GetAllBook)
		r.Get("/{id}", h.Handler.GetSingleBook)
		r.Put("/{id}", h.Handler.UpdateBook)
	})
}
