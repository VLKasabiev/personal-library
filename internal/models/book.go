package models

import "time"

type BookStatus string

const (
    StatusWant    BookStatus = "WANT"
    StatusReading BookStatus = "READING"
    StatusDone    BookStatus = "DONE"
)

type Book struct {
	ID        int        `json:"id" db:"id"`
    UserID    int        `json:"user_id" db:"user_id"`
    Title     string     `json:"title" db:"title"`
    Author    string     `json:"author" db:"author"`
    Year      int        `json:"year" db:"year"`
    ISBN      string     `json:"isbn" db:"isbn"`
    Status    BookStatus     `json:"status" db:"status"`
    Rating    int        `json:"rating" db:"rating"`
    Note      string     `json:"note" db:"note"`
    CreatedAt time.Time  `json:"created_at" db:"created_at"`
    UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
    DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}