package module

import (
	"database/sql"

	"github.com/bayusetiawan1948/belajar-go-chi/handler"
	"github.com/bayusetiawan1948/belajar-go-chi/model"
	"github.com/bayusetiawan1948/belajar-go-chi/service"
)

type ModuleBook struct {
	Handler *handler.BookHandler
}

func BookModule(db *sql.DB) *ModuleBook {
	model := model.NewBookModel(db)
	svc := service.NewBookService(model)
	h := handler.NewBookHandler(svc)
	return &ModuleBook{Handler: h}
}
