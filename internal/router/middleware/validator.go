package middleware

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
	"bytes"

    "github.com/labstack/echo/v4"
)

func AllowedFieldsMiddleware(allowedFields ...string) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            body, err := io.ReadAll(c.Request().Body)
            if err != nil {
                return c.JSON(http.StatusBadRequest, map[string]interface{}{
                    "status": "error",
                    "error":  "ошибка чтения тела запроса",
                })
            }
            
            c.Request().Body = io.NopCloser(bytes.NewBuffer(body))

            if len(body) == 0 {
                return next(c)
            }

            var data map[string]interface{}
            if err := json.Unmarshal(body, &data); err != nil {
                return c.JSON(http.StatusBadRequest, map[string]interface{}{
                    "status": "error",
                    "error":  "некорректный JSON формат",
                })
            }

            allowed := make(map[string]bool)
            for _, field := range allowedFields {
                allowed[field] = true
            }

            var extraFields []string
            for field := range data {
                if !allowed[field] {
                    extraFields = append(extraFields, field)
                }
            }

            if len(extraFields) > 0 {
                return c.JSON(http.StatusBadRequest, map[string]interface{}{
                    "status": "error",
                    "error":  fmt.Sprintf("запрос содержит лишние поля: %v. Разрешены только: %v", 
                        extraFields, allowedFields),
                })
            }

            return next(c)
        }
    }
}