package handler

import (
	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/pgsql"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/rest"
	"github.com/jmoiron/sqlx"
)

func InitialHandler(db *sqlx.DB, cfg *configs.Config) *rest.Handler {
	userRepo := pgsql.NewUserMySQLRepository(db)
	userService := usecases.NewUserService(userRepo, cfg)
	userHandler := rest.NewUserHandler(userService)

	handler := rest.ProvideHandler(userHandler)
	return handler
}
