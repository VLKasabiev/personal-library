package main

import (
	"context"
	"personal-library/internal/config"
	"personal-library/internal/service"
	"personal-library/internal/repository"
	"personal-library/pkg/logs"
	"personal-library/pkg/postgres"
	myHandler "personal-library/internal/router/handler"

	"github.com/labstack/echo/v4"
	"github.com/labstack/gommon/log"
)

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

    h := myHandler.NewHandler(bookSvc, userSvc, cfg)

    router := echo.New()

    h.MapRoutes(router)

    router.Logger.Fatal(router.Start(":" + cfg.GetWebPort()))
}