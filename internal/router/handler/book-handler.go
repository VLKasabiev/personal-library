package http

import (
	"net/http"
	"personal-library/internal/dto"
	"personal-library/internal/router/middleware"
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
		//books.PATCH("/:id", h.UpdateBook)
		books.PATCH("/:id/rating", h.UpdateRating, middleware.AllowedFieldsMiddleware("rating"))
		books.PATCH("/:id/status", h.UpdateStatus, middleware.AllowedFieldsMiddleware("status"))
		books.DELETE("/:id", h.DeleteBook)
	}
}

// GetStatusesCount возвращает статистику по статусам книг
// @Summary Получить статистику статусов книг
// @Description Возвращает количество книг по каждому статусу для текущего пользователя
// @Tags Books
// @Produce json
// @Success 200 {object} Response{data=dto.StatusesCountResponse} "Статистика по статусам"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /books/summary/statuses [get]
func (h *Handler) GetStatusesCount(c echo.Context) error {
	h.logger.Info("Fetching books statuses count")

    counts, err := h.bookService.GetStatusesCount(c.Request().Context())
    if err != nil {
		h.logger.Errorf("Failed to fetch statuses count: %v", err)
		return h.errorHandler.HandleError(c, err)
    }

    h.logger.Info("Successfully fetched statuses count")
    return h.errorHandler.HandleSuccess(c, http.StatusOK, counts)
}


// GetBookByID возвращает книгу по ID
// @Summary Получить книгу по ID
// @Description Возвращает детальную информацию о книге по её идентификатору
// @Tags Books
// @Produce json
// @Param id path int true "ID книги" minimum(1)
// @Success 200 {object} Response{data=models.Book} "Информация о книге"
// @Failure 400 {object} Response "Неверный ID"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 403 {object} Response "Доступ запрещен (чужая книга)"
// @Failure 404 {object} Response "Книга не найдена"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /books/{id} [get]
func (h *Handler) GetBookByID(c echo.Context) error {
	id, err := h.parseID(c)
    if err != nil {
        return err
    }

	h.logger.Infof("Fetching book by ID: %d", id)

	book, err := h.bookService.GetBookByID(c.Request().Context(), id)
	if err != nil {
		h.logger.Errorf("Failed to fetch book %d: %v", id, err)
		return h.errorHandler.HandleError(c, err)
	}
	
	h.logger.Infof("Successfully fetched book: %d", id)
	return h.errorHandler.HandleSuccess(c, http.StatusOK, book)
}


// GetBooks возвращает список книг с фильтрацией и пагинацией
// @Summary Получить список книг
// @Description Возвращает отфильтрованный список книг текущего пользователя с пагинацией
// @Tags Books
// @Produce json
// @Param page query int false "Номер страницы" default(1) minimum(1)
// @Param page_size query int false "Размер страницы" default(10) minimum(1) maximum(100)
// @Param title query string false "Фильтр по названию" minlength(1)
// @Param author query string false "Фильтр по автору" minlength(1)
// @Param isbn query string false "Фильтр по ISBN" length(13)
// @Param status query string false "Фильтр по статусу" Enums(WANT, READING, DONE)
// @Param rating query int false "Фильтр по рейтингу" minimum(1) maximum(5)
// @Param year_from query int false "Год начала диапазона" minimum(0) maximum(2100)
// @Param year_to query int false "Год конца диапазона" minimum(0) maximum(2100)
// @Param rating_from query int false "Рейтинг от" minimum(1) maximum(5)
// @Param rating_to query int false "Рейтинг до" minimum(1) maximum(5)
// @Param sort_by query string false "Поле для сортировки" Enums(created_at, title, year, rating)
// @Param sort_order query string false "Направление сортировки" Enums(asc, desc)
// @Success 200 {object} Response{data=object{books=[]models.Book,pagination=object}} "Список книг"
// @Failure 400 {object} Response "Неверные параметры запроса"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /books [get]
func (h *Handler) GetBooks(c echo.Context) error {
	var filter dto.BookFilter

	if err := c.Bind(&filter); err != nil {
		h.logger.Errorf("Failed to bind filter: %v", err)
		return c.JSON(http.StatusBadRequest, Response{
			Status: "error",
			Error:  "invalid query parameters",
		})
	}

	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.PageSize == 0 {
		filter.PageSize = 10
	}

	if err := c.Validate(&filter); err != nil {
		h.logger.Errorf("Validation error: %v", err)
		return h.errorHandler.HandleError(c, err)
	}

	h.logger.Infof("Fetching books with filter: %+v", filter)

	books, total, err := h.bookService.GetBooks(
		c.Request().Context(),
		&filter,
	)
	if err != nil {
		h.logger.Errorf("Failed to fetch books: %v", err)
		return h.errorHandler.HandleError(c, err)
	}

	h.logger.Infof("Successfully fetched %d books (total: %d)", len(books), total)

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

// CreateBook создает новую книгу
// @Summary Создать книгу
// @Description Создает новую книгу с указанными данными для текущего пользователя
// @Tags Books
// @Accept json
// @Produce json
// @Param request body dto.CreateBookRequest true "Данные для создания книги"
// @Success 200 {object} Response{data=models.Book} "Созданная книга"
// @Failure 400 {object} Response "Неверные данные запроса"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /books [post]
func (h *Handler) CreateBook(c echo.Context) error {
	h.logger.Info("Creating new book")

	var createReq dto.CreateBookRequest
	if err := h.bindAndValidate(c, &createReq); err != nil {
        return err
    }

	createdBook, err := h.bookService.CreateBook(c.Request().Context(), &createReq)
	if err != nil {
		h.logger.Errorf("Failed to create book: %v", err)
		return h.errorHandler.HandleError(c, err)
	}

	h.logger.Infof("Successfully created book with ID: %d", createdBook.ID)
	return h.errorHandler.HandleSuccess(c, http.StatusOK, createdBook)
}


// CreateByISBN создает книгу по ISBN
// @Summary Создать книгу по ISBN
// @Description Создает книгу, автоматически заполняя данные из внешнего API OpenLibrary по ISBN
// @Tags Books
// @Accept json
// @Produce json
// @Param request body dto.CreateBookByISBNRequest true "ISBN для создания книги"
// @Success 200 {object} Response{data=models.Book} "Созданная книга"
// @Failure 400 {object} Response "Неверный ISBN или данные"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 404 {object} Response "Книга с таким ISBN не найдена во внешнем API"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /books/by-isbn [post]
func (h *Handler) CreateByISBN(c echo.Context) error {
	var createReq dto.CreateBookByISBNRequest

	if err := h.bindAndValidate(c, &createReq); err != nil {
        return err
    }
    
	h.logger.Infof("Creating book by ISBN: %s", createReq.ISBN)
    createdBook, err := h.bookService.CreateBookByISBN(c.Request().Context(), &createReq)
    if err != nil {
		h.logger.Errorf("Failed to create book by ISBN %s: %v", createReq.ISBN, err)
		return h.errorHandler.HandleError(c, err)
    }
    
	h.logger.Infof("Successfully created book by ISBN %s with ID: %d", createReq.ISBN, createdBook.ID)
	return h.errorHandler.HandleSuccess(c, http.StatusOK, createdBook)
}

// Restore восстанавливает мягко удаленную книгу
// @Summary Восстановить книгу
// @Description Восстанавливает ранее мягко удаленную книгу (сбрасывает deleted_at)
// @Tags Books
// @Produce json
// @Param id path int true "ID книги" minimum(1)
// @Success 200 {object} Response{data=models.Book} "Восстановленная книга"
// @Failure 400 {object} Response "Неверный ID или книга не была удалена"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 403 {object} Response "Доступ запрещен (чужая книга)"
// @Failure 404 {object} Response "Книга не найдена"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /books/{id}/restore [post]
func (h *Handler) Restore(c echo.Context) error {
	id, err := h.parseID(c)
    if err != nil {
		h.logger.Warnf("Invalid restore book ID format: %s", c.Param("id"))
        return err
    }
    
	h.logger.Infof("Restoring book with ID: %d", id)
    req := &dto.RestoreRequest{
        ID: id,
    }

	if err := c.Validate(req); err != nil {
		h.logger.Errorf("Validation error: %v", err)
		return h.errorHandler.HandleError(c, err)
	}
    
    restoredBook, err := h.bookService.RestoreBook(c.Request().Context(), req)
    if err != nil {
		h.logger.Errorf("Failed to restore book %d: %v", id, err)
		return h.errorHandler.HandleError(c, err)
    }
    
	h.logger.Infof("Successfully restored book: %d", id)
	return h.errorHandler.HandleSuccess(c, http.StatusOK, restoredBook)
}


// UpdateRating обновляет рейтинг книги
// @Summary Обновить рейтинг
// @Description Обновляет рейтинг книги (только для книг со статусом DONE)
// @Tags Books
// @Accept json
// @Produce json
// @Param id path int true "ID книги" minimum(1)
// @Param request body dto.UpdateRatingRequest true "Новый рейтинг"
// @Success 200 {object} Response{data=models.Book} "Обновленная книга"
// @Failure 400 {object} Response "Неверные данные запроса"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 403 {object} Response "Доступ запрещен (чужая книга) или книга не прочитана"
// @Failure 404 {object} Response "Книга не найдена"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /books/{id}/rating [patch]
func (h *Handler) UpdateRating(c echo.Context) error {
	var updateRatingReq dto.UpdateRatingRequest
    
    id, err := h.parseIDAndBind(c, &updateRatingReq)
    if err != nil {
        return err
    }

	h.logger.Infof("Updating rating for book %d to: %d", id, updateRatingReq.Rating)

	updatedBook, err := h.bookService.UpdateRating(c.Request().Context(), id, &updateRatingReq)
	if err != nil {
		h.logger.Errorf("Failed to update rating for book %d: %v", id, err)
		return h.errorHandler.HandleError(c, err)
	}

	h.logger.Infof("Successfully updated rating for book: %d", id)
	return h.errorHandler.HandleSuccess(c, http.StatusOK, updatedBook)

}


// UpdateStatus обновляет статус книги
// @Summary Обновить статус
// @Description Обновляет статус книги (WANT, READING, DONE)
// @Tags Books
// @Accept json
// @Produce json
// @Param id path int true "ID книги" minimum(1)
// @Param request body dto.UpdateStatusRequest true "Новый статус"
// @Success 200 {object} Response{data=models.Book} "Обновленная книга"
// @Failure 400 {object} Response "Неверные данные запроса"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 403 {object} Response "Доступ запрещен (чужая книга)"
// @Failure 404 {object} Response "Книга не найдена"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /books/{id}/status [patch]
func (h *Handler) UpdateStatus(c echo.Context) error {
	var updateStatusReq dto.UpdateStatusRequest
    
    id, err := h.parseIDAndBind(c, &updateStatusReq)
    if err != nil {
        return err
    }

	h.logger.Infof("Updating status for book %d to: %s", id, updateStatusReq.Status)

	updatedBook, err := h.bookService.UpdateStatus(c.Request().Context(), id, &updateStatusReq)
	if err != nil {
		h.logger.Errorf("Failed to update status for book %d: %v", id, err)
		return h.errorHandler.HandleError(c, err)
	}

	h.logger.Infof("Successfully updated status for book: %d", id)
	return h.errorHandler.HandleSuccess(c, http.StatusOK, updatedBook)
}


// DeleteBook мягко удаляет книгу
// @Summary Удалить книгу
// @Description Мягкое удаление книги (устанавливает deleted_at)
// @Tags Books
// @Produce json
// @Param id path int true "ID книги" minimum(1)
// @Success 200 {object} Response{data=object{message=string}} "Сообщение об успешном удалении"
// @Failure 400 {object} Response "Неверный ID"
// @Failure 401 {object} Response "Неавторизован"
// @Failure 403 {object} Response "Доступ запрещен (чужая книга)"
// @Failure 404 {object} Response "Книга не найдена"
// @Failure 500 {object} Response "Внутренняя ошибка сервера"
// @Router /books/{id} [delete]
func (h *Handler) DeleteBook(c echo.Context) error {
	id, err := h.parseID(c)
    if err != nil {
        return err
    }

	h.logger.Infof("Soft deleting book: %d", id)
	if err := h.bookService.DeleteBook(c.Request().Context(), id); err != nil {
		h.logger.Errorf("Failed to delete book %d: %v", id, err)
		return h.errorHandler.HandleError(c, err)
	}

	h.logger.Infof("Successfully soft deleted book: %d", id)
	return c.JSON(http.StatusOK, Response{
		Status: "success",
		Data:   map[string]string{"message": "книга успешно удалена"},
	})
}