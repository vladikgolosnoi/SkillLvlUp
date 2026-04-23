package repository

import (
	"context"
	"skilllvlup/internal/entity"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CategoryRepo struct {
	pool *pgxpool.Pool
}

func NewCategoryRepo(pool *pgxpool.Pool) *CategoryRepo {
	return &CategoryRepo{pool: pool}
}

func (r *CategoryRepo) GetAll(ctx context.Context) ([]entity.Category, error) {
	query := `SELECT id, name, description FROM categories ORDER BY name ASC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]entity.Category, 0)
	for rows.Next() {
		var c entity.Category
		err := rows.Scan(&c.ID, &c.Name, &c.Description)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func (r *CategoryRepo) GetByID(ctx context.Context, id int64) (entity.Category, error) {
	query := `SELECT id, name, description FROM categories WHERE id = $1`
	var c entity.Category
	err := r.pool.QueryRow(ctx, query, id).Scan(&c.ID, &c.Name, &c.Description)
	return c, err
}

func (r *CategoryRepo) Create(ctx context.Context, c entity.Category) (int64, error) {
	query := `INSERT INTO categories (name, description) VALUES ($1, $2) RETURNING id`
	var id int64
	err := r.pool.QueryRow(ctx, query, c.Name, c.Description).Scan(&id)
	return id, err
}
