package main

import (
	"context"
	"fmt"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/mysql"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/rest"
	"github.com/jmoiron/sqlx"
	"log"

	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/cnc-csku/recruiting-web-backend/middlewares"
	"github.com/gofiber/fiber/v2"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	app := fiber.New()

	ctx := context.Background()

	cfg := configs.NewConfig()

	//pgURI := fmt.Sprintf("s:%s@tcp(%s:%s)/%s",
	//	cfg.DBUsername, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)
	pgURI := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUsername, cfg.DBPassword, cfg.DBName)

	db, err := sqlx.ConnectContext(ctx, "pgx", pgURI)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	userRepo := mysql.NewUserMySQLRepository(db)
	userService := usecases.NewUserService(userRepo, cfg)
	userHandler := rest.NewUserHandler(userService)

	app.Post("/register", userHandler.Register)
	app.Post("/login", userHandler.Login)

	app.Use(middlewares.JwtMiddleware(cfg.JWTSecret))

	if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		log.Fatal(err)
	}
}
