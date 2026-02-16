package service

import (
	"context"
	"errors"
	"personal-library/internal/models"
	"personal-library/internal/repository"
)

type UserService struct {
	repo *repository.UserRepo
}

func NewUserService(repo *repository.UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(ctx context.Context, user *models.User) error {
	if user.Email == "" {
		return errors.New("email обязателен для заполнения")
	}

	existing, _ := s.repo.GetByEmail(ctx, user.Email)
	if existing != nil {
		return errors.New("пользователь с таким email уже существует")
	}

	return s.repo.Create(ctx, user)
}

func (s *UserService) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) UpdateProfile(ctx context.Context, user *models.User) error {
	return s.repo.Update(ctx, user)
}

func (s *UserService) DeleteAccount(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}