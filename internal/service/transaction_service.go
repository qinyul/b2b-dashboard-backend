package service

import (
	"context"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/domain"
)

type transactionService struct {
	repo domain.TransactionRepository
}

func NewTransactionService(repo domain.TransactionRepository) domain.TransactionService {
	return &transactionService{repo: repo}
}

func (s *transactionService) GetTransactions(ctx context.Context, userID string, filter domain.TransactionFilter) (*domain.PaginatedTransactions, error) {
	return s.repo.FetchAll(ctx, userID, filter)
}

func (s *transactionService) GetTransaction(ctx context.Context, userID, txID string) (*domain.Transaction, error) {
	return s.repo.GetByID(ctx, userID, txID)
}

func (s *transactionService) CreateTransaction(ctx context.Context, userID string, tx *domain.Transaction) error {
	// Apply business rules and defaults
	if tx.Status == "" {
		tx.Status = "cleared"
	}

	return s.repo.Create(ctx, userID, tx)
}

func (s *transactionService) UpdateTransaction(ctx context.Context, userID string, tx *domain.Transaction) error {
	return s.repo.Update(ctx, userID, tx)
}

func (s *transactionService) DeleteTransaction(ctx context.Context, userID, txID string) error {
	return s.repo.SoftDelete(ctx, userID, txID)
}
