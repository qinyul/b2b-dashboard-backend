package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
)

type categoryService struct {
	repo domain.CategoryRepository
}

func NewCategoryService(repo domain.CategoryRepository) domain.CategoryService {
	return &categoryService{repo: repo}
}

func (s *categoryService) GetCategories(ctx context.Context, userID string, filter domain.CategoryFilter) (*domain.PaginatedCategories, error) {
	log := logger.FromContext(ctx)
	log.Info("Fetching categories", slog.String("user_id", userID))

	categories, err := s.repo.FetchAll(ctx, userID, filter)
	if err != nil {
		log.Error("Failed to fetch categories",
			slog.String("user_id", userID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	return categories, nil
}

func (s *categoryService) GetCategory(ctx context.Context, userID, categoryID string) (*domain.Category, error) {
	log := logger.FromContext(ctx)
	log.Info("Fetching category",
		slog.String("category_id", categoryID),
		slog.String("user_id", userID),
	)

	cat, err := s.repo.GetByID(ctx, userID, categoryID)
	if err != nil {
		log.Error("Failed to fetch category",
			slog.String("category_id", categoryID),
			slog.String("error", err.Error()),
		)
		return nil, err
	}
	return cat, nil
}

func (s *categoryService) CreateCategory(ctx context.Context, userID string, name string) (*domain.Category, bool, error) {
	log := logger.FromContext(ctx)

	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return nil, false, errors.New("category name is required")
	}

	// Check if category already exists (case-insensitively) for user or system default
	existingCat, err := s.repo.FindByName(ctx, userID, trimmedName)
	if err != nil {
		log.Error("Failed to check existing category",
			slog.String("name", trimmedName),
			slog.String("user_id", userID),
			slog.String("error", err.Error()),
		)
		return nil, false, err
	}

	if existingCat != nil {
		log.Info("Category already exists, returning existing category",
			slog.String("category_id", existingCat.ID),
			slog.String("name", existingCat.Name),
			slog.Bool("is_default", existingCat.IsDefault),
		)
		return existingCat, false, nil
	}

	newCat := &domain.Category{
		Name:      trimmedName,
		IsDefault: false,
		UserID:    userID,
	}

	log.Info("Attempting to create category",
		slog.String("name", newCat.Name),
		slog.String("user_id", userID),
	)

	err = s.repo.Create(ctx, userID, newCat)
	if err != nil {
		log.Error("Failed to create category in database",
			slog.String("name", newCat.Name),
			slog.String("error", err.Error()),
		)
		return nil, false, err
	}

	log.Info("Category successfully created", slog.String("category_id", newCat.ID))
	return newCat, true, nil
}

func (s *categoryService) Delete(ctx context.Context, userID, categoryID string) error {
	log := logger.FromContext(ctx)
	log.Info("Attempting to delete category",
		slog.String("category_id", categoryID),
		slog.String("user_id", userID),
	)

	cat, err := s.repo.GetByID(ctx, userID, categoryID)
	if err != nil {
		log.Error("Category to delete was not found",
			slog.String("category_id", categoryID),
			slog.String("error", err.Error()),
		)
		return errors.New("category not found")
	}

	if cat.IsDefault {
		log.Warn("Attempted to delete protected default category",
			slog.String("category_id", categoryID),
			slog.String("user_id", userID),
		)
		return errors.New("cannot delete default category")
	}

	err = s.repo.Delete(ctx, userID, categoryID)
	if err != nil {
		log.Error("Failed to delete category in database",
			slog.String("category_id", categoryID),
			slog.String("error", err.Error()),
		)
		return err
	}

	log.Info("Category successfully deleted", slog.String("category_id", categoryID))
	return nil
}
