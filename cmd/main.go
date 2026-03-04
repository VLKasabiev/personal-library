package main

import (
	"context"
	"personal-library/internal/config"
	"personal-library/internal/service"
	"personal-library/internal/repository"
	"personal-library/pkg/logs"
	"personal-library/pkg/postgres"
	"github.com/go-playground/validator/v10"
    customValidator "personal-library/internal/validator"
	myHandler "personal-library/internal/router/handler"
    echoSwagger "github.com/swaggo/echo-swagger"
    _ "personal-library/docs"
	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

// @title Personal Library API
// @version 1.0
// @description API для управления личной библиотекой
// @host localhost:8585
// @BasePath /api/v1
func main() {
	ctx := context.Background()

	logger := logs.NewLogger(false)

	cfg, err := config.NewConfig()
	if err != nil {
		logger.Fatal(err)
	}

	db, err := postgres.Connect(ctx, cfg.Postgres)
	if err != nil {
		logger.Fatal(err)
	}
	defer db.Close()
	log.Info("Postgres successfully connected")

    bookRepo := repository.NewBookRepo(db)
    userRepo := repository.NewUserRepo(db)

    bookSvc := service.NewBookService(bookRepo)
    userSvc := service.NewUserService(userRepo, cfg)

    h := myHandler.NewHandler(bookSvc, userSvc, cfg, logger)

    router := echo.New()
	router.Validator = &customValidator.CustomValidator{
		Validator: validator.New(),
	}
	router.GET("/swagger/*", echoSwagger.WrapHandler)

    h.MapRoutes(router)

    router.Logger.Fatal(router.Start(":" + cfg.GetWebPort()))
}