package http

import (
    "personal-library/internal/service"
    "github.com/labstack/echo/v4"
)

type Handler struct {
    bookService *service.BookService
    userService *service.UserService
}

func NewHandler(b *service.BookService, u *service.UserService) *Handler {
    return &Handler{
        bookService: b,
        userService: u,
    }
}

func (h *Handler) MapRoutes(e *echo.Echo) {
    v1 := e.Group("/api/v1")

    h.initBookRoutes(v1)
    h.initUserRoutes(v1)
}