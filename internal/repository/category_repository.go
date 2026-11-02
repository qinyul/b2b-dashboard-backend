package repository

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
)

type categoryRepository struct {
	pool *pgxpool.Pool
}

func NewCategoryRepository(pool *pgxpool.Pool) domain.CategoryRepository {
	return &categoryRepository{pool: pool}
}

func (r *categoryRepository) FetchAll(ctx context.Context, userID string, filter domain.CategoryFilter) (*domain.PaginatedCategories, error) {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return nil, err
	}

	whereClause := "WHERE (is_default = true OR user_id = $1)"
	args := []interface{}{userID}
	argID := 2

	if filter.Search != "" {
		whereClause += fmt.Sprintf(" AND name ILIKE $%d", argID)
		args = append(args, "%"+filter.Search+"%")
		argID++
	}

	var total int
	if err := txDB.QueryRow(ctx, "SELECT count(*) FROM categories "+whereClause, args...).Scan(&total); err != nil {
		return nil, err
	}

	if filter.Limit <= 0 {
		filter.Limit = 50
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}

	offset := (filter.Page - 1) * filter.Limit
	query := fmt.Sprintf(
		"SELECT id, name, is_default, COALESCE(user_id::text, '') FROM categories %s ORDER BY is_default DESC, name ASC LIMIT $%d OFFSET $%d",
		whereClause, argID, argID+1,
	)
	args = append(args, filter.Limit, offset)

	rows, err := txDB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		var cat domain.Category
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.IsDefault, &cat.UserID); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	if categories == nil {
		categories = []domain.Category{}
	}

	totalPages := int(math.Ceil(float64(total) / float64(filter.Limit)))
	if totalPages == 0 {
		totalPages = 1
	}

	if err := txDB.Commit(ctx); err != nil {
		return nil, err
	}

	return &domain.PaginatedCategories{
		Data:       categories,
		Total:      total,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalPages: totalPages,
	}, nil
}

func (r *categoryRepository) GetByID(ctx context.Context, userID, categoryID string) (*domain.Category, error) {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return nil, err
	}

	query := `
		SELECT id, name, is_default, COALESCE(user_id::text, '') 
		FROM categories 
		WHERE id = $1 AND (is_default = true OR user_id = $2)
	`
	var cat domain.Category
	err = txDB.QueryRow(ctx, query, categoryID, userID).Scan(&cat.ID, &cat.Name, &cat.IsDefault, &cat.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("category not found")
		}
		return nil, err
	}

	if err := txDB.Commit(ctx); err != nil {
		return nil, err
	}

	return &cat, nil
}

func (r *categoryRepository) FindByName(ctx context.Context, userID string, name string) (*domain.Category, error) {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return nil, err
	}

	query := `
		SELECT id, name, is_default, COALESCE(user_id::text, '')
		FROM categories
		WHERE LOWER(name) = LOWER($1) AND (user_id = $2 OR is_default = true)
		LIMIT 1;
	`
	var cat domain.Category
	err = txDB.QueryRow(ctx, query, name, userID).Scan(&cat.ID, &cat.Name, &cat.IsDefault, &cat.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	if err := txDB.Commit(ctx); err != nil {
		return nil, err
	}

	return &cat, nil
}

func (r *categoryRepository) Create(ctx context.Context, userID string, category *domain.Category) error {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return err
	}

	category.IsDefault = false
	category.UserID = userID

	if category.ID != "" {
		query := `
			INSERT INTO categories (id, name, is_default, user_id) 
			VALUES ($1, $2, false, $3)
		`
		_, err = txDB.Exec(ctx, query, category.ID, category.Name, userID)
	} else {
		query := `
			INSERT INTO categories (name, is_default, user_id) 
			VALUES ($1, false, $2) 
			RETURNING id
		`
		err = txDB.QueryRow(ctx, query, category.Name, userID).Scan(&category.ID)
	}

	if err != nil {
		return err
	}

	return txDB.Commit(ctx)
}

func (r *categoryRepository) Delete(ctx context.Context, userID, categoryID string) error {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return err
	}

	query := `
		DELETE FROM categories 
		WHERE id = $1 AND (user_id = $2 OR user_id IS NULL) AND is_default = false
	`
	cmd, err := txDB.Exec(ctx, query, categoryID, userID)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return errors.New("category not found or cannot be deleted")
	}

	return txDB.Commit(ctx)
}
