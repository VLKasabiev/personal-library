package service

import (
	"fmt"
	"context"
	"errors"
	"personal-library/internal/models"
	"personal-library/internal/repository"
	"personal-library/internal/config"
	"personal-library/internal/dto"
	"personal-library/internal/utils"
	myErrors "personal-library/internal/errors"
)

type UserService struct {
	repo *repository.UserRepo
	cfg  *config.Config
}

func NewUserService(repo *repository.UserRepo, cfg *config.Config) *UserService {
	return &UserService{
		repo: repo,
		cfg:  cfg,
	}
}

func (s *UserService) Register(ctx context.Context, user *models.User) error {
	if user.Email == "" {
		return errors.New("email обязателен для заполнения")
	}

	existing, _ := s.repo.GetByEmail(ctx, user.Email)
	if existing != nil {
		return errors.New("пользователь с таким email уже существует")
	}

    hashedPassword, err := utils.HashPassword(user.Password)
    if err != nil {
        return fmt.Errorf("ошибка при хешировании пароля: %w", err)
    }
    user.Password = hashedPassword

	return s.repo.Create(ctx, user)
}

func (s *UserService) GetUserByID(ctx context.Context, id int) (*models.User, error) {
	currentUserID, err := GetUserIDFromContext(ctx)
    if err != nil {
        return nil, err
    }

    if id != currentUserID {
        return nil, myErrors.ErrAccessDenied
    }
	user, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return nil, myErrors.ErrUserNotFound
    }

    return user, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, id int, req dto.UpdateUserRequest) (*models.User, error) {
	existingUser, err := s.GetUserByID(ctx, id)
    if err != nil {
        return nil, err
    }

	if req.Name != nil {
        existingUser.Name = *req.Name
    }
    if req.Email != nil {
        existingUser.Email = *req.Email
    }
    if req.Password != nil {
        existingUser.Password = *req.Password
    }

	if err := s.repo.Update(ctx, existingUser); err != nil {
        return nil, err
    }

    return existingUser, nil
}

func (s *UserService) DeleteAccount(ctx context.Context, id int) error {
	currentUserID, err := GetUserIDFromContext(ctx)
    if err != nil {
        return err
    }

    if id != currentUserID {
        return errors.New("access denied")
    }
	return s.repo.Delete(ctx, id)
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, error) {

	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return "", myErrors.ErrUserNotFoundByEmail
	}
	
    if !utils.CheckPasswordHash(password, user.Password) {
        return "", myErrors.ErrInvalidPassword
    }

	token, err := models.GenerateToken(
		user.ID,
		s.cfg.JWT.SecretKey,
		s.cfg.JWT.ExpiresIn,
	)

	if err != nil {
		return "", err
	}

	return token, nil
}