package repository

import (
	"context"
	"errors"
	"skilllvlup/internal/entity"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) Create(ctx context.Context, user entity.User) (int64, error) {
	query := `INSERT INTO users (email, password, name, avatar_url, preferences, secret_question, secret_answer) 
              VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	var id int64
	err := r.pool.QueryRow(ctx, query,
		user.Email, user.Password, user.Name, user.AvatarURL, user.Preferences, user.SecretQuestion, user.SecretAnswer).Scan(&id)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, entity.ErrUserAlreadyExists
		}
		return 0, err
	}

	return id, nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	query := `SELECT id, email, password, name, avatar_url, preferences, secret_question, secret_answer, created_at 
              FROM users WHERE email = $1`
	var user entity.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name, &user.AvatarURL, &user.Preferences, &user.SecretQuestion, &user.SecretAnswer, &user.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, entity.ErrUserNotFound
		}
		return entity.User{}, err
	}

	return user, nil
}

func (r *UserRepo) GetByID(ctx context.Context, id int64) (entity.User, error) {
	query := `SELECT id, email, password, name, avatar_url, preferences, secret_question, secret_answer, created_at 
              FROM users WHERE id = $1`
	var user entity.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name, &user.AvatarURL, &user.Preferences, &user.SecretQuestion, &user.SecretAnswer, &user.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, entity.ErrUserNotFound
		}
		return entity.User{}, err
	}

	return user, nil
}

func (r *UserRepo) Update(ctx context.Context, user entity.User) error {
	// Добавляем password в UPDATE, чтобы можно было сбросить пароль
	query := `UPDATE users SET name = $1, avatar_url = $2, preferences = $3, password = $4 WHERE id = $5`
	_, err := r.pool.Exec(ctx, query, user.Name, user.AvatarURL, user.Preferences, user.Password, user.ID)
	return err
}

func (r *UserRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.pool.Exec(ctx, query, id)
	return err
}
