package module

import (
	"database/sql"

	"github.com/bayusetiawan1948/belajar-go-chi/handler"
	"github.com/bayusetiawan1948/belajar-go-chi/model"
	"github.com/bayusetiawan1948/belajar-go-chi/service"
)

type ModuleAuth struct {
	Handler *handler.AuthHandler
}

func AuthModule(db *sql.DB) *ModuleAuth {
	modelAuth := model.NewAuthModel(db)
	modelUser := model.NewUserModel(db)
	svc := service.NewAuthService(modelAuth, modelUser)
	h := handler.NewAuthHandler(svc)
	return &ModuleAuth{Handler: h}
}
