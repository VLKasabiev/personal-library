package http

import (
	"personal-library/internal/config"
	"personal-library/internal/router/middleware"
	"personal-library/internal/service"
	"github.com/labstack/gommon/log"
	"github.com/labstack/echo/v4"
	"fmt"
	"strconv"
	"net/http"
)

type Handler struct {
    bookService *service.BookService
    userService *service.UserService
    cfg         *config.Config
	errorHandler *ErrorHandler
	logger       *log.Logger
}

func NewHandler(
	b *service.BookService,
	u *service.UserService,
	cfg *config.Config,
	logger *log.Logger,
) *Handler {
	return &Handler{
		bookService: b,
		userService: u,
		cfg:         cfg,
		errorHandler: NewErrorHandler(),
		logger:       logger,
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

func (h *Handler) parseID(c echo.Context) (int, error) {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        h.logger.Warnf("Invalid ID format: %s", c.Param("id"))
        c.JSON(http.StatusBadRequest, Response{
            Status: "error",
            Error:  "неверный формат ID",
        })
		return 0, err
    }

    if id <= 0 {
        h.logger.Warnf("ID in query must be positive: %d", id)
        c.JSON(http.StatusBadRequest, Response{
            Status: "error",
            Error:  "ID in query must be positive",
        })
        return 0, fmt.Errorf("invalid ID: %d", id)
    }
    return id, nil
}

func (h *Handler) bindAndValidate(c echo.Context, req interface{}) error {
    if err := c.Bind(req); err != nil {
        h.logger.Warnf("Bind error: %v", err)
        c.JSON(http.StatusBadRequest, Response{
            Status: "error",
            Error:  "некорректный формат данных",
        })
		return err
    }
    
    if err := c.Validate(req); err != nil {
        h.logger.Warnf("Validation error: %v", err)
        c.JSON(http.StatusBadRequest, Response{
            Status: "error",
            Error:  err.Error(),
        })
        return err
    }
    
    return nil
}

func (h *Handler) parseIDAndBind(c echo.Context, req interface{}) (int, error) {
    id, err := h.parseID(c)
    if err != nil {
        return 0, err
    }
    
    if err := h.bindAndValidate(c, req); err != nil {
        return 0, err
    }
    
    return id, nil
}