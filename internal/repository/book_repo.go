package repository

import (
	"context"
	"time"
	"personal-library/internal/models"
    "personal-library/pkg/postgres"
    "personal-library/internal/dto"
	"fmt"
)

type BookRepo struct {
	db *postgres.DB
}

func NewBookRepo(db *postgres.DB) *BookRepo {
	return &BookRepo{db: db}
}

func (r *BookRepo) GetStatusesCountByUser(ctx context.Context, userID int) (*dto.StatusesCountResponse, error) {
    query := `
        SELECT 
            COUNT(*) FILTER (WHERE status = $1) as want_count,
            COUNT(*) FILTER (WHERE status = $2) as reading_count,
            COUNT(*) FILTER (WHERE status = $3) as done_count
        FROM books
        WHERE user_id = $4 AND deleted_at IS NULL
    `

    var resp dto.StatusesCountResponse
    err := r.db.QueryRow(ctx, query, 
        models.StatusWant, 
        models.StatusReading, 
        models.StatusDone,
        userID,
    ).Scan(
        &resp.StatusWant,
        &resp.StatusReading,
        &resp.StatusDone,
    )

    if err != nil {
        return nil, fmt.Errorf("failed to get statuses count for user %d: %w", userID, err)
    }

    return &resp, nil
}

func (r *BookRepo) GetByIDIncludeDeleted(ctx context.Context, id int) (*models.Book, error) {
    query := `SELECT * FROM books WHERE id = $1`
    
    var book models.Book
    err := r.db.QueryRow(ctx, query, id).Scan(
        &book.ID,
        &book.UserID,
        &book.Title,
        &book.Author,
        &book.Year,
        &book.ISBN,
        &book.Status,
        &book.Rating,
        &book.Note,
        &book.CreatedAt,
        &book.UpdatedAt,
        &book.DeletedAt,
    )
    
    if err != nil {
        return nil, err
    }
    
    return &book, nil
}

func (r *BookRepo) Restore(ctx context.Context, id int) error {
    query := `UPDATE books SET deleted_at = NULL, updated_at = $1 WHERE id = $2`
    
    _, err := r.db.Exec(ctx, query, time.Now(), id)
    if err != nil {
        return fmt.Errorf("failed to restore book: %w", err)
    }
    
    return nil
}

func (r *BookRepo) Create(ctx context.Context, book *models.Book) (*models.Book, error) {
	query := `
        INSERT INTO books (user_id, title, author, year, isbn, status, rating, note)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING id, created_at, updated_at`
    
    err := r.db.QueryRow(ctx, query,
        book.UserID, book.Title, book.Author, book.Year, 
        book.ISBN, book.Status, book.Rating, book.Note,
    ).Scan(&book.ID, &book.CreatedAt, &book.UpdatedAt)

    if err != nil {
        return nil, err
    }

    return book, nil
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
	query := `UPDATE books SET deleted_at = $1 WHERE id = $2`
	
	now := time.Now()
	_, err := r.db.Exec(ctx, query, now, id)
	return err
}

func (r *BookRepo) FindBooks(ctx context.Context, params map[string]interface{}) ([]models.Book, int, error) {
    baseQuery := `FROM books WHERE deleted_at IS NULL`
    args := []interface{}{}
    counter := 1
    
    if userID, ok := params["user_id"]; ok {
        baseQuery += fmt.Sprintf(" AND user_id = $%d", counter)
        args = append(args, userID)
        counter++
    }
    
    if title, ok := params["title"]; ok {
        baseQuery += fmt.Sprintf(" AND title ILIKE $%d", counter)
        args = append(args, title)
        counter++
    }
    
    if author, ok := params["author"]; ok {
        baseQuery += fmt.Sprintf(" AND author ILIKE $%d", counter)
        args = append(args, author)
        counter++
    }
    
    if isbn, ok := params["isbn"]; ok {
        baseQuery += fmt.Sprintf(" AND isbn = $%d", counter)
        args = append(args, isbn)
        counter++
    }
    
    if status, ok := params["status"]; ok {
        baseQuery += fmt.Sprintf(" AND status = $%d", counter)
        args = append(args, status)
        counter++
    }
    
    if rating, ok := params["rating"]; ok {
        baseQuery += fmt.Sprintf(" AND rating = $%d", counter)
        args = append(args, rating)
        counter++
    }
    
    if yearFrom, ok := params["year_from"]; ok {
        baseQuery += fmt.Sprintf(" AND year >= $%d", counter)
        args = append(args, yearFrom)
        counter++
    }
    
    if yearTo, ok := params["year_to"]; ok {
        baseQuery += fmt.Sprintf(" AND year <= $%d", counter)
        args = append(args, yearTo)
        counter++
    }
    
    if ratingFrom, ok := params["rating_from"]; ok {
        baseQuery += fmt.Sprintf(" AND rating >= $%d", counter)
        args = append(args, ratingFrom)
        counter++
    }
    
    if ratingTo, ok := params["rating_to"]; ok {
        baseQuery += fmt.Sprintf(" AND rating <= $%d", counter)
        args = append(args, ratingTo)
        counter++
    }
    
    countQuery := `SELECT COUNT(*) ` + baseQuery
    var total int
    err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
    if err != nil {
        return nil, 0, fmt.Errorf("ошибка подсчета книг: %w", err)
    }
    
    if total == 0 {
        return []models.Book{}, 0, nil
    }
    
    sortBy := "created_at"
    if val, ok := params["sort_by"]; ok {
        sortBy = val.(string)
    }
    
    sortOrder := "desc"
    if val, ok := params["sort_order"]; ok {
        sortOrder = val.(string)
    }
    
    allowedSortFields := map[string]bool{
        "title": true, "author": true, "year": true, 
        "rating": true, "created_at": true, "updated_at": true,
    }
    
    if !allowedSortFields[sortBy] {
        sortBy = "created_at"
    }
    
    if sortOrder != "asc" && sortOrder != "desc" {
        sortOrder = "desc"
    }
    
    query := `SELECT * ` + baseQuery
    query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)
    
    if limit, ok := params["limit"]; ok {
        query += fmt.Sprintf(" LIMIT $%d", counter)
        args = append(args, limit)
        counter++
    }
    
    if offset, ok := params["offset"]; ok {
        query += fmt.Sprintf(" OFFSET $%d", counter)
        args = append(args, offset)
        counter++
    }
    
    rows, err := r.db.Query(ctx, query, args...)
    if err != nil {
        return nil, 0, fmt.Errorf("ошибка получения книг: %w", err)
    }
    defer rows.Close()
    
    var books []models.Book
    for rows.Next() {
        var book models.Book
        err := rows.Scan(
            &book.ID, &book.UserID, &book.Title, &book.Author,
            &book.Year, &book.ISBN, &book.Status, &book.Rating,
            &book.Note, &book.CreatedAt, &book.UpdatedAt, &book.DeletedAt,
        )
        if err != nil {
            return nil, 0, fmt.Errorf("ошибка сканирования книги: %w", err)
        }
        books = append(books, book)
    }
    
    if err = rows.Err(); err != nil {
        return nil, 0, fmt.Errorf("ошибка при итерации по книгам: %w", err)
    }
    
    return books, total, nil
}