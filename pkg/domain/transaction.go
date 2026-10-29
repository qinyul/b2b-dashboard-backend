package domain

import (
	"context"
	"time"
)

type Transaction struct {
	ID           string     `json:"id"`
	Date         string     `json:"date"`
	CategoryID   string     `json:"categoryId"`
	CategoryName string     `json:"categoryName,omitempty"`
	Type         string     `json:"type"`
	Amount       int64      `json:"amount"`
	Description  string     `json:"description"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"createdAt,omitempty"`
	DeletedAt    *time.Time `json:"-"`
}

type TransactionFilter struct {
	Search     string
	Type       string
	CategoryID string
	Page       int
	Limit      int
}

type PaginatedTransactions struct {
	Data       []Transaction `json:"data"`
	Total      int           `json:"total"`
	Page       int           `json:"page"`
	Limit      int           `json:"limit"`
	TotalPages int           `json:"totalPages"`
}

type TransactionRepository interface {
	FetchAll(ctx context.Context, userID string, filter TransactionFilter) (*PaginatedTransactions, error)
	GetByID(ctx context.Context, userID, txID string) (*Transaction, error)
	Create(ctx context.Context, userID string, tx *Transaction) error
	Update(ctx context.Context, userID string, tx *Transaction) error
	SoftDelete(ctx context.Context, userID, txID string) error
}

type TransactionService interface {
	GetTransactions(ctx context.Context, userID string, filter TransactionFilter) (*PaginatedTransactions, error)
	GetTransaction(ctx context.Context, userID, txID string) (*Transaction, error)
	CreateTransaction(ctx context.Context, userID string, tx *Transaction) error
	UpdateTransaction(ctx context.Context, userID string, tx *Transaction) error
	DeleteTransaction(ctx context.Context, userID, txID string) error
}
