package http

import (
    "log"
    "personal-library/internal/errors"
    
    "github.com/labstack/echo/v4"
)

type ErrorHandler struct {
    // TODO
    // нужно будет добавить логгер
}

func NewErrorHandler() *ErrorHandler {
    return &ErrorHandler{}
}

// type Response struct {
//     Status string      `json:"status"`
//     Data   interface{} `json:"data,omitempty"`
//     Error  string      `json:"error,omitempty"`
// }

func (h *ErrorHandler) HandleError(c echo.Context, err error) error {
    status := errors.GetHTTPStatus(err)
    
    if status == 500 {
        log.Printf("Internal server error: %v", err)
        return c.JSON(status, Response{
            Status: "error",
            Error:  "внутренняя ошибка сервера",
        })
    }
    
    return c.JSON(status, Response{
        Status: "error",
        Error:  err.Error(),
    })
}

func (h *ErrorHandler) HandleSuccess(c echo.Context, status int, data interface{}) error {
    return c.JSON(status, Response{
        Status: "success",
        Data:   data,
    })
}