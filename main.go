package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/go-sql-driver/mysql"

	"github.com/bayusetiawan1948/belajar-go-chi/config"
	"github.com/bayusetiawan1948/belajar-go-chi/database"
	"github.com/bayusetiawan1948/belajar-go-chi/module"
	"github.com/bayusetiawan1948/belajar-go-chi/routes"
)

func main() {
	r := chi.NewRouter()

	r.Use(middleware.Logger)

	cfg := config.LoadDBConfig()
	initDb := database.InitMySQL(cfg.DSN())

	bookModule := module.BookModule(initDb)
	authModule := module.AuthModule(initDb)

	routes.RegisterBookRoutes(r, bookModule)
	routes.RegisterAuthRoutes(r, authModule)

	http.ListenAndServe(":3000", r)
}
