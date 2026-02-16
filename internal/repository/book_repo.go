package repository

import (
	"context"
	"time"
	"personal-library/internal/models"
    "personal-library/pkg/postgres"
)

type BookRepo struct {
	db *postgres.DB
}

func NewBookRepo(db *postgres.DB) *BookRepo {
	return &BookRepo{db: db}
}

// 1. CREATE - Создание новой книги
func (r *BookRepo) Create(ctx context.Context, book *models.Book) error {
	query := `
		INSERT INTO books (user_id, title, author, year, isbn, status, rating, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRow(ctx, query,
		book.UserID, book.Title, book.Author, book.Year, 
		book.ISBN, book.Status, book.Rating, book.Note,
	).Scan(&book.ID, &book.CreatedAt, &book.UpdatedAt)

	return err
}

func (r *BookRepo) GetByID(ctx context.Context, id int) (*models.Book, error) {
	var book models.Book
	query := `SELECT id, user_id, title, author, year, isbn, status, rating, note, created_at, updated_at 
	          FROM books WHERE id = $1 AND deleted_at IS NULL`

	err := r.db.QueryRow(ctx, query, id).Scan(
		&book.ID, &book.UserID, &book.Title, &book.Author, &book.Year,
		&book.ISBN, &book.Status, &book.Rating, &book.Note,
		&book.CreatedAt, &book.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *BookRepo) GetByUserID(ctx context.Context, userID int) ([]models.Book, error) {
	query := `SELECT id, user_id, title, author, year, isbn, status, rating, note, created_at, updated_at 
	          FROM books WHERE user_id = $1 AND deleted_at IS NULL`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(
			&b.ID, &b.UserID, &b.Title, &b.Author, &b.Year,
			&b.ISBN, &b.Status, &b.Rating, &b.Note,
			&b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, err
		}
		books = append(books, b)
	}
	return books, nil
}

func (r *BookRepo) Update(ctx context.Context, book *models.Book) error {
	query := `
		UPDATE books 
		SET title=$1, author=$2, year=$3, isbn=$4, status=$5, rating=$6, note=$7, updated_at=$8
		WHERE id=$9 AND deleted_at IS NULL`

	book.UpdatedAt = time.Now()

	_, err := r.db.Exec(ctx, query,
		book.Title, book.Author, book.Year, book.ISBN, 
		book.Status, book.Rating, book.Note, book.UpdatedAt, 
		book.ID,
	)
	return err
}

func (r *BookRepo) Delete(ctx context.Context, id int) error {
	// Мы не удаляем строку физически, а помечаем поле deleted_at
	query := `UPDATE books SET deleted_at = $1 WHERE id = $2`
	
	now := time.Now()
	_, err := r.db.Exec(ctx, query, now, id)
	return err
}