package http

import (
	"net/http"
	"personal-library/internal/models"
	"strconv"

	"github.com/labstack/echo/v4"
)

func (h *Handler) initBookRoutes(api *echo.Group) {
	books := api.Group("/books")
	{
		books.POST("", h.CreateBook)
		books.GET("", h.GetBooks)
		books.GET("/:id", h.GetBookByID)
		books.PATCH("/:id", h.UpdateBook)
		books.DELETE("/:id", h.DeleteBook)
	}
}

func (h *Handler) CreateBook(c echo.Context) error {
	var book models.Book
	
	if err := c.Bind(&book); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "некорректный формат данных"})
	}

	if err := h.bookService.CreateBook(c.Request().Context(), &book); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, book)
}

func (h *Handler) GetBooks(c echo.Context) error {
	userID, _ := strconv.Atoi(c.QueryParam("user_id"))
	if userID == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "user_id обязателен"})
	}

	books, err := h.bookService.GetUserBooks(c.Request().Context(), userID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "не удалось получить список книг"})
	}

	return c.JSON(http.StatusOK, books)
}

func (h *Handler) GetBookByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "неверный формат ID"})
	}

	book, err := h.bookService.GetBookByID(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "книга не найдена"})
	}

	return c.JSON(http.StatusOK, book)
}

func (h *Handler) UpdateBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "неверный формат ID"})
	}

	var book models.Book
	if err := c.Bind(&book); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "некорректные данные для обновления"})
	}
	
	book.ID = id

	if err := h.bookService.UpdateBook(c.Request().Context(), &book); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "не удалось обновить книгу"})
	}

	return c.JSON(http.StatusOK, book)
}

func (h *Handler) DeleteBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "неверный формат ID"})
	}

	if err := h.bookService.DeleteBook(c.Request().Context(), id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "не удалось удалить книгу"})
	}

	return c.NoContent(http.StatusNoContent)
}