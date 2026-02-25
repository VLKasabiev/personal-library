package http

import (
	"net/http"
	"personal-library/internal/dto"
	"personal-library/internal/router/middleware"
	"strconv"
	"personal-library/internal/helper"
	"github.com/labstack/echo/v4"
)


func (h *Handler) initBookRoutes(api *echo.Group) {
	books := api.Group("/books")
	{
		books.POST("", h.CreateBook)
		books.POST("/by-isbn", h.CreateByISBN)
		books.POST("/:id/restore", h.Restore)
		books.GET("/summary/statuses", h.GetStatusesCount)
		books.GET("", h.GetBooks)
		books.GET("/:id", h.GetBookByID)
		books.PATCH("/:id", h.UpdateBook)
		books.PATCH("/:id/rating", h.UpdateRating, middleware.AllowedFieldsMiddleware("rating"))
		books.PATCH("/:id/status", h.UpdateStatus, middleware.AllowedFieldsMiddleware("status"))
		books.DELETE("/:id", h.DeleteBook)
	}
}

func (h *Handler) GetStatusesCount(c echo.Context) error {
    counts, err := h.bookService.GetStatusesCount(c.Request().Context())
    if err != nil {
		return h.errorHandler.HandleError(c, err)
    }
    
    return h.errorHandler.HandleSuccess(c, http.StatusOK, counts)
}

func (h *Handler) GetBookByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "неверный формат ID",
		})
	}

	book, err := h.bookService.GetBookByID(c.Request().Context(), id)
	if err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return h.errorHandler.HandleSuccess(c, http.StatusOK, book)
}

func (h *Handler) GetBooks(c echo.Context) error {
    filter := helper.BindBookFilter(c)
    
    books, total, err := h.bookService.GetBooks(c.Request().Context(), filter)
    if err != nil {
		return h.errorHandler.HandleError(c, err)
    }
    
    return c.JSON(http.StatusOK, Response{
        Status: "success",
        Data: map[string]interface{}{
            "books": books,
            "pagination": map[string]interface{}{
                "page":        filter.Page,
                "page_size":   filter.PageSize,
                "total":       total,
                "total_pages": (total + filter.PageSize - 1) / filter.PageSize,
            },
        },
    })
}

func (h *Handler) CreateBook(c echo.Context) error {
	
	var createReq dto.CreateBookRequest
    if err := c.Bind(&createReq); err != nil {
        return c.JSON(http.StatusBadRequest, Response{
            Status: "error",
            Error:  "некорректный формат данных",
        })
    }

	createdBook, err := h.bookService.CreateBook(c.Request().Context(), &createReq)
	if err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return h.errorHandler.HandleSuccess(c, http.StatusOK, createdBook)
}

func (h *Handler) CreateByISBN(c echo.Context) error {
	var createReq dto.CreateBookByISBNRequest
    
    if err := c.Bind(&createReq); err != nil {
        return c.JSON(http.StatusBadRequest, Response{
            Status: "error",
            Error:  "некорректный формат данных",
        })
    }
    
    createdBook, err := h.bookService.CreateBookByISBN(c.Request().Context(), &createReq)
    if err != nil {
		return h.errorHandler.HandleError(c, err)
    }
    
	return h.errorHandler.HandleSuccess(c, http.StatusOK, createdBook)
}
func (h *Handler) Restore(c echo.Context) error {
    id, err := strconv.Atoi(c.Param("id"))
    if err != nil {
        return c.JSON(http.StatusBadRequest, Response{
            Status: "error",
            Error:  "некорректный ID книги",
        })
    }
    
    req := &dto.RestoreRequest{
        ID: id,
    }
    
    restoredBook, err := h.bookService.RestoreBook(c.Request().Context(), req)
    if err != nil {
		return h.errorHandler.HandleError(c, err)
    }
    
	return h.errorHandler.HandleSuccess(c, http.StatusOK, restoredBook)
}

func (h *Handler) UpdateBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "неверный формат ID",
		})
	}

	var updateReq dto.UpdateBookRequest
	if err := c.Bind(&updateReq); err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "некорректные данные для обновления",
		})
	}
	

	updatedBook, err := h.bookService.UpdateBook(c.Request().Context(), id, &updateReq)
	if err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return h.errorHandler.HandleSuccess(c, http.StatusOK, updatedBook)
}

func (h *Handler) UpdateRating(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "неверный формат ID",
		})
	}
	
	var updateRatingReq dto.UpdateRatingRequest
	if err := c.Bind(&updateRatingReq); err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "некорректные данные для обновления",
		})
	}

	updatedBook, err := h.bookService.UpdateRating(c.Request().Context(), id, &updateRatingReq)
	if err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return h.errorHandler.HandleSuccess(c, http.StatusOK, updatedBook)

}

func (h *Handler) UpdateStatus(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "неверный формат ID",
		})
	}
	
	var updateStatusReq dto.UpdateStatusRequest
	if err := c.Bind(&updateStatusReq); err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "некорректные данные для обновления",
		})
	}

	updatedBook, err := h.bookService.UpdateStatus(c.Request().Context(), id, &updateStatusReq)
	if err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return h.errorHandler.HandleSuccess(c, http.StatusOK, updatedBook)
}

func (h *Handler) DeleteBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "неверный формат ID",
		})
	}

	if err := h.bookService.DeleteBook(c.Request().Context(), id); err != nil {
		return h.errorHandler.HandleError(c, err)
	}

	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   map[string]string{"message": "книга успешно удалена"},
	})
}