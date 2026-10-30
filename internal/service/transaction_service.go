package service

import (
	"context"
	"log/slog"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
)

type transactionService struct {
	repo domain.TransactionRepository
}

func NewTransactionService(repo domain.TransactionRepository) domain.TransactionService {
	return &transactionService{repo: repo}
}

func (s *transactionService) GetTransactions(ctx context.Context, userID string, filter domain.TransactionFilter) (*domain.PaginatedTransactions, error) {
	log := logger.FromContext(ctx)
	log.Info("Fetching transactions",
		slog.String("user_id", userID))
	tx, err := s.repo.FetchAll(ctx, userID, filter)
	if err != nil {
		log.Error("Failed to fetch transactions",
			slog.String("user_id", userID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	return tx, nil
}

func (s *transactionService) GetTransaction(ctx context.Context, userID, txID string) (*domain.Transaction, error) {
	log := logger.FromContext(ctx)
	log.Info("Fetching transaction",
		slog.String("tx_id", txID),
		slog.String("user_id", userID),
	)
	tx, err := s.repo.GetByID(ctx, userID, txID)
	if err != nil {
		log.Error("Failed to fetch transaction",
			slog.String("tx_id", txID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	return tx, nil
}

func (s *transactionService) CreateTransaction(ctx context.Context, userID string, tx *domain.Transaction) error {
	log := logger.FromContext(ctx)

	// Apply business rules and defaults
	if tx.Status == "" {
		tx.Status = "cleared"
	}

	log.Info("Attempting to create transaction",
		slog.String("tx_id", tx.ID),
		slog.String("user_id", userID),
		slog.Int64("amount", tx.Amount),
	)

	err := s.repo.Create(ctx, userID, tx)
	if err != nil {
		log.Error("Failed to create transaction in database",
			slog.String("tx_id", tx.ID),
			slog.String("error", err.Error()),
		)
		return err
	}

	log.Info("Transaction successfully created", slog.String("tx_id", tx.ID))
	return nil
}

func (s *transactionService) UpdateTransaction(ctx context.Context, userID string, tx *domain.Transaction) error {
	log := logger.FromContext(ctx)
	log.Info("Attempting to update transaction",
		slog.String("tx_id", tx.ID),
		slog.String("user_id", userID),
	)
	err := s.repo.Update(ctx, userID, tx)
	if err != nil {
		log.Error("Failed to update transaction in database",
			slog.String("tx_id", tx.ID),
			slog.String("error", err.Error()),
		)
		return err
	}
	log.Info("Transaction successfully updated", slog.String("tx_id", tx.ID))
	return nil
}

func (s *transactionService) DeleteTransaction(ctx context.Context, userID, txID string) error {
	log := logger.FromContext(ctx)
	log.Info("Attempting to delete transaction",
		slog.String("tx_id", txID),
		slog.String("user_id", userID),
	)
	err := s.repo.SoftDelete(ctx, userID, txID)
	if err != nil {
		log.Error("Failed to delete transaction in database",
			slog.String("tx_id", txID),
			slog.String("error", err.Error()),
		)
		return err
	}
	log.Info("Transaction successfully deleted", slog.String("tx_id", txID))
	return nil
}
