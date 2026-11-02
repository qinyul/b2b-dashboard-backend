package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
)

type transactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) domain.TransactionRepository {
	return &transactionRepository{pool: pool}
}

// setRLS applies the user context to the database transaction
func setRLS(ctx context.Context, txDB pgx.Tx, userID string) error {
	log := logger.FromContext(ctx)

	claimsJSON := fmt.Sprintf(`{"sub": "%s"}`, userID)
	_, err := txDB.Exec(ctx, "SELECT set_config('request.jwt.claims', $1, true)", claimsJSON)
	if err != nil {
		log.Error("Failed to set RLS context", "error", err.Error())
		return err
	}
	return nil
}

func (r *transactionRepository) FetchAll(ctx context.Context, userID string, filter domain.TransactionFilter) (*domain.PaginatedTransactions, error) {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return nil, err
	}

	whereClause := "WHERE t.deleted_at IS NULL"
	args := []interface{}{}
	argId := 1

	if filter.Type != "" && filter.Type != "all" {
		whereClause += fmt.Sprintf(" AND t.type = $%d", argId)
		args = append(args, filter.Type)
		argId++
	}
	if filter.CategoryID != "" && filter.CategoryID != "all" {
		whereClause += fmt.Sprintf(" AND t.category_id = $%d", argId)
		args = append(args, filter.CategoryID)
		argId++
	}
	if filter.Search != "" {
		whereClause += fmt.Sprintf(" AND t.description ILIKE $%d", argId)
		args = append(args, "%"+filter.Search+"%")
		argId++
	}

	var total int
	if err := txDB.QueryRow(ctx, "SELECT count(*) FROM transactions t "+whereClause, args...).Scan(&total); err != nil {
		return nil, err
	}

	offset := (filter.Page - 1) * filter.Limit
	query := `
		SELECT t.id, t.date, t.category_id, c.name, t.type, t.amount, t.description, t.status 
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		` + whereClause + fmt.Sprintf(" ORDER BY t.date DESC, t.created_at DESC LIMIT $%d OFFSET $%d", argId, argId+1)

	args = append(args, filter.Limit, offset)
	rows, err := txDB.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []domain.Transaction
	for rows.Next() {
		var tx domain.Transaction
		var date time.Time
		var catID, catName *string

		if err := rows.Scan(&tx.ID, &date, &catID, &catName, &tx.Type, &tx.Amount, &tx.Description, &tx.Status); err == nil {
			if catID != nil {
				tx.CategoryID = *catID
			}
			if catName != nil {
				tx.CategoryName = *catName
			}
			tx.Date = date.Format("2006-01-02")
			txs = append(txs, tx)
		}
	}
	if txs == nil {
		txs = []domain.Transaction{}
	}

	txDB.Commit(ctx)
	return &domain.PaginatedTransactions{
		Data:       txs,
		Total:      total,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalPages: int(math.Ceil(float64(total) / float64(filter.Limit))),
	}, nil
}

func (r *transactionRepository) GetByID(ctx context.Context, userID, txID string) (*domain.Transaction, error) {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return nil, err
	}

	query := `
		SELECT t.id, t.date, t.category_id, c.name, t.type, t.amount, t.description, t.status 
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		WHERE t.id = $1 AND t.deleted_at IS NULL
	`
	var tx domain.Transaction
	var date time.Time
	var catID, catName *string

	err = txDB.QueryRow(ctx, query, txID).Scan(&tx.ID, &date, &catID, &catName, &tx.Type, &tx.Amount, &tx.Description, &tx.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("transaction not found")
		}
		return nil, err
	}

	if catID != nil {
		tx.CategoryID = *catID
	}
	if catName != nil {
		tx.CategoryName = *catName
	}
	tx.Date = date.Format("2006-01-02")

	txDB.Commit(ctx)
	return &tx, nil
}

func (r *transactionRepository) Create(ctx context.Context, userID string, tx *domain.Transaction) error {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return err
	}

	var categoryID *string
	if tx.CategoryID != "" {
		categoryID = &tx.CategoryID
	}

	if tx.ID != "" {
		query := `
			INSERT INTO transactions (id, date, category_id, type, amount, description, status, user_id) 
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`
		_, err = txDB.Exec(ctx, query, tx.ID, tx.Date, categoryID, tx.Type, tx.Amount, tx.Description, tx.Status, userID)
	} else {
		query := `
			INSERT INTO transactions (date, category_id, type, amount, description, status, user_id) 
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`
		err = txDB.QueryRow(ctx, query, tx.Date, categoryID, tx.Type, tx.Amount, tx.Description, tx.Status, userID).Scan(&tx.ID)
	}

	if err != nil {
		return err
	}

	return txDB.Commit(ctx)
}

func (r *transactionRepository) Update(ctx context.Context, userID string, tx *domain.Transaction) error {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return err
	}

	var categoryID *string
	if tx.CategoryID != "" {
		categoryID = &tx.CategoryID
	}

	query := `
		UPDATE transactions 
		SET date = $1, category_id = $2, type = $3, amount = $4, description = $5, status = $6
		WHERE id = $7 AND user_id = $8 AND deleted_at IS NULL
	`
	cmd, err := txDB.Exec(ctx, query, tx.Date, categoryID, tx.Type, tx.Amount, tx.Description, tx.Status, tx.ID, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("transaction not found or deleted")
	}

	return txDB.Commit(ctx)
}

func (r *transactionRepository) SoftDelete(ctx context.Context, userID, txID string) error {
	txDB, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer txDB.Rollback(ctx)

	if err := setRLS(ctx, txDB, userID); err != nil {
		return err
	}

	query := `UPDATE transactions SET deleted_at = NOW() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`
	cmd, err := txDB.Exec(ctx, query, txID, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("transaction not found or already deleted")
	}

	return txDB.Commit(ctx)
}
