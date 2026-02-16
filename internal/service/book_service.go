package service

import (
	"context"
	"personal-library/internal/models"
	"personal-library/internal/repository"
)

type BookService struct {
	repo *repository.BookRepo
}

func NewBookService(repo *repository.BookRepo) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) CreateBook(ctx context.Context, book *models.Book) error {
	return s.repo.Create(ctx, book)
}

func (s *BookService) GetBookByID(ctx context.Context, id int) (*models.Book, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *BookService) GetUserBooks(ctx context.Context, userID int) ([]models.Book, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *BookService) UpdateBook(ctx context.Context, book *models.Book) error {
	return s.repo.Update(ctx, book)
}

func (s *BookService) DeleteBook(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}