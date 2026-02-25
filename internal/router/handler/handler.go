package http

import (
    "personal-library/internal/service"
    "github.com/labstack/echo/v4"
    "personal-library/internal/config"
    "personal-library/internal/router/middleware"
)

type Handler struct {
    bookService *service.BookService
    userService *service.UserService
    cfg         *config.Config
	errorHandler *ErrorHandler
}

func NewHandler(
	b *service.BookService,
	u *service.UserService,
	cfg *config.Config,
) *Handler {
	return &Handler{
		bookService: b,
		userService: u,
		cfg:         cfg,
		errorHandler: NewErrorHandler(),
	}
}

func (h *Handler) MapRoutes(e *echo.Echo) {

	v1 := e.Group("/api/v1")

	// 🔓 Публичные
	h.initPublicUserRoutes(v1)

	// 🔒 Защищённая группа
	secured := v1.Group("")
	secured.Use(middleware.AuthMiddleware(h.cfg.JWT.SecretKey))

	// защищённые user
	h.initPrivateUserRoutes(secured)

	// защищённые book
	h.initBookRoutes(secured)
}