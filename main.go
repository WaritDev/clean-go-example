package main

import (
	"context"
	"fmt"
	"log"

	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/internal/handler"
	googleAuth "github.com/cnc-csku/recruiting-web-backend/internal/infrastructure/auth"
	"github.com/cnc-csku/recruiting-web-backend/internal/infrastructure/storage"
	"github.com/cnc-csku/recruiting-web-backend/router"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func main() {
	app := fiber.New(fiber.Config{
		BodyLimit: 10 * 1024 * 1024,
	})

	ctx := context.Background()

	cfg := configs.NewConfig()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSAllowOrigins,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: true,
		AllowMethods:     "GET, POST, PUT, DELETE, PATCH",
	}))

	pgURI := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUsername, cfg.DBPassword, cfg.DBName)

	db, err := sqlx.ConnectContext(ctx, "pgx", pgURI)

	if err != nil {
		log.Fatal(err)
	} else {
		log.Println("\U0001FAD9\u0020 Connected to database")
	}

	defer db.Close()

	googleAuth.InitGoogleAuth(cfg)

	// Minio
	s3Client := storage.NewMinIOClient(ctx, cfg)

	_handler := handler.InitialHandler(db, s3Client, cfg)
	router.GoogleAuthRouter(app, _handler)
	router.RegisterApiRouter(app, _handler, cfg)
	router.QuestionApiRouter(app, _handler)
	router.NisitQuestionRouter(app, _handler)
	router.InterviewRouter(app, _handler)

	if err := app.Listen(fmt.Sprintf(":%s", cfg.Port)); err != nil {
		log.Fatal(err)
	}
}
