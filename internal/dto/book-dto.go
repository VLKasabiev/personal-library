package dto

import (
    "personal-library/internal/models"
    "github.com/creasty/defaults"
    "fmt"
)

type RestoreRequest struct {
    ID int `json:"id"` 
}

type CreateBookByISBNRequest struct {
    ISBN string `json:"isbn" binding:"required"`
}

type StatusesCountResponse struct {
    StatusWant int    `json:"want"` 
    StatusReading int `json:"reading"`
    StatusDone int    `json:"done"`
}

type UpdateRatingRequest struct {
    Rating int `json:"rating" validate:"required,min=1,max=5"`
}

type UpdateStatusRequest struct {
    BookStatus string `json:"status" validate:"required,oneof=WANT READING DONE"`
}

type UpdateBookRequest struct {
    Title  *string `json:"title,omitempty"`
    Author *string `json:"author,omitempty"`
    Year   *int    `json:"year,omitempty"`
    ISBN   *string `json:"isbn,omitempty"`
    Status *models.BookStatus `json:"status,omitempty"`
    Rating *int    `json:"rating,omitempty"`
    Note   *string `json:"note,omitempty"`
}

// Можно добавить и для создания книги
type CreateBookRequest struct {
    Title  string `json:"title" binding:"required"`
    Author string `json:"author" binding:"required"`
    Year   int    `json:"year"`
    ISBN   string `json:"isbn"`
    Status models.BookStatus `json:"status"`
    Rating int    `json:"rating"`
    Note   string `json:"note"`
}

type BookFilter struct {
    // Текстовые поля (опционально)
    Title  *string `json:"title" query:"title"`
    Author *string `json:"author" query:"author"`
    ISBN   *string `json:"isbn" query:"isbn"`
    
    // Точные значения (опционально)
    Status *string `json:"status" query:"status"`
    Rating *int    `json:"rating" query:"rating"`
    
    // Числовые диапазоны (опционально)
    YearFrom   *int `json:"year_from" query:"year_from"`
    YearTo     *int `json:"year_to" query:"year_to"`
    RatingFrom *int `json:"rating_from" query:"rating_from"`
    RatingTo   *int `json:"rating_to" query:"rating_to"`
    
    // Пагинация (всегда есть значения по умолчанию)
    Page     int `json:"page" query:"page" default:"1"`
    PageSize int `json:"page_size" query:"page_size" default:"10"`
    
    // Сортировка (всегда есть значения по умолчанию)
    SortBy    string `json:"sort_by" query:"sort_by" default:"created_at"`
    SortOrder string `json:"sort_order" query:"sort_order" default:"desc"`
}

// Валидация фильтра (опционально)
func (f *BookFilter) Validate() error {
    // Валидация статуса, если указан
    if f.Status != nil {
        validStatuses := map[string]bool{
            "WANT": true, "READING": true, "DONE": true,
        }
        if !validStatuses[*f.Status] {
            return fmt.Errorf("недопустимый статус: %s", *f.Status)
        }
    }
    
    // Валидация рейтинга, если указан
    if f.Rating != nil && (*f.Rating < 1 || *f.Rating > 5) {
        return fmt.Errorf("рейтинг должен быть от 1 до 5")
    }
    
    // Валидация диапазонов
    if f.RatingFrom != nil && (*f.RatingFrom < 1 || *f.RatingFrom > 5) {
        return fmt.Errorf("rating_from должен быть от 1 до 5")
    }
    
    if f.RatingTo != nil && (*f.RatingTo < 1 || *f.RatingTo > 5) {
        return fmt.Errorf("rating_to должен быть от 1 до 5")
    }
    
    if f.RatingFrom != nil && f.RatingTo != nil && *f.RatingTo < *f.RatingFrom {
        return fmt.Errorf("rating_to не может быть меньше rating_from")
    }
    
    if f.YearFrom != nil && f.YearTo != nil && *f.YearTo < *f.YearFrom {
        return fmt.Errorf("year_to не может быть меньше year_from")
    }
    
    return nil
}

// Конструктор с дефолтами
func NewBookFilter() *BookFilter {
    filter := &BookFilter{}
    defaults.Set(filter) // устанавливаем дефолты из тегов
    return filter
}