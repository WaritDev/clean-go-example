package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cnc-csku/recruiting-web-backend/internal/handler"
	"github.com/cnc-csku/recruiting-web-backend/router"
	"github.com/jmoiron/sqlx"

	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/gofiber/fiber/v2"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	app := fiber.New()

	ctx := context.Background()

	cfg := configs.NewConfig()

	pgURI := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUsername, cfg.DBPassword, cfg.DBName)

	db, err := sqlx.ConnectContext(ctx, "pgx", pgURI)

	if err != nil {
		log.Fatal(err)
	} else {
		log.Println("\U0001FAD9\u0020 Connected to database")
	}

	defer db.Close()

	_handler := handler.InitialHandler(db, cfg)

	router.QuestionApiRouter(app, _handler)
	router.RegisterApiRputer(app, _handler, cfg)

	if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		log.Fatal(err)
	}
}
