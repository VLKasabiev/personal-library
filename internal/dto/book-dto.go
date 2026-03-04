package dto

import (
    "personal-library/internal/models"
)
//
//  Простые Запросы
//
type RestoreRequest struct {
    ID int `json:"id" validate:"required,gt=0"`
}

type CreateBookByISBNRequest struct {
    ISBN string `json:"isbn" validate:"required,len=13"`
}

type UpdateRatingRequest struct {
    Rating int `json:"rating" validate:"required,min=1,max=5"`
}

type UpdateStatusRequest struct {
    Status models.BookStatus `json:"status" validate:"required,oneof=WANT READING DONE"`
}


//
// 🔹 Создание книги
//

type CreateBookRequest struct {
    Title  string            `json:"title" validate:"required,min=1" example:"Clean Code"`
	Author string            `json:"author" validate:"required,min=1" example:"Robert C. Martin"`
	Year   int               `json:"year" validate:"omitempty,gte=0,lte=2026" example:"2008"`
	ISBN   string            `json:"isbn" validate:"omitempty,len=13" example:"9780132350884"`
	Status models.BookStatus `json:"status" validate:"required,oneof=WANT READING DONE" example:"READING"`
	Rating int               `json:"rating" validate:"min=1,max=5" example:"5"`
	Note   string            `json:"note" validate:"omitempty,max=1000" example:"Отличная книга"`
}

//
// 🔹 Частичное обновление
//

type UpdateBookRequest struct {
	Title  *string            `json:"title,omitempty" validate:"omitempty,min=1"`
	Author *string            `json:"author,omitempty" validate:"omitempty,min=1"`
	Year   *int               `json:"year,omitempty" validate:"omitempty,gte=0,lte=2100"`
	ISBN   *string            `json:"isbn,omitempty" validate:"omitempty,len=13"`
	Status *models.BookStatus `json:"status,omitempty" validate:"omitempty,oneof=WANT READING DONE"`
	Rating *int               `json:"rating,omitempty" validate:"omitempty,min=1,max=5"`
	Note   *string            `json:"note,omitempty" validate:"omitempty,max=1000"`
}

//
// 🔹 Ответы
//

type StatusesCountResponse struct {
	StatusWant    int `json:"want"`
	StatusReading int `json:"reading"`
	StatusDone    int `json:"done"`
}

//
// 🔹 Фильтр книг (query params)
//

type BookFilter struct {
	Title  *string `query:"title" validate:"omitempty,min=1"`
	Author *string `query:"author" validate:"omitempty,min=1"`
	ISBN   *string `query:"isbn" validate:"omitempty,len=13"`

	Status *string `query:"status" validate:"omitempty,oneof=WANT READING DONE"`
	Rating *int    `query:"rating" validate:"omitempty,min=1,max=5"`

	YearFrom   *int `query:"year_from" validate:"omitempty,gte=0,lte=2100"`
	YearTo     *int `query:"year_to" validate:"omitempty,gte=0,lte=2100"`
	RatingFrom *int `query:"rating_from" validate:"omitempty,min=1,max=5"`
	RatingTo   *int `query:"rating_to" validate:"omitempty,min=1,max=5"`

	Page     int    `query:"page" validate:"gte=1"`
	PageSize int    `query:"page_size" validate:"gte=1,lte=100"`

	SortBy    string `query:"sort_by" validate:"omitempty,oneof=created_at title year rating"`
	SortOrder string `query:"sort_order" validate:"omitempty,oneof=asc desc"`
}