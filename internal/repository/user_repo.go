package repository

import (
	"context"

	"personal-library/internal/models"
    "personal-library/pkg/postgres"
)

type UserRepo struct {
	db *postgres.DB
}

func NewUserRepo(db *postgres.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (name, email) 
		VALUES ($1, $2) 
		RETURNING id`

	err := r.db.QueryRow(ctx, query, user.Name, user.Email).Scan(&user.ID)
	return err
}

func (r *UserRepo) GetByID(ctx context.Context, id int) (*models.User, error) {
	var user models.User
	query := `SELECT id, name, email FROM users WHERE id = $1`

	err := r.db.QueryRow(ctx, query, id).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	query := `SELECT id, name, email FROM users WHERE email = $1`

	err := r.db.QueryRow(ctx, query, email).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) Update(ctx context.Context, user *models.User) error {
	query := `UPDATE users SET name = $1, email = $2 WHERE id = $3`

	_, err := r.db.Exec(ctx, query, user.Name, user.Email, user.ID)
	return err
}

func (r *UserRepo) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id = $1`

	_, err := r.db.Exec(ctx, query, id)
	return err
}