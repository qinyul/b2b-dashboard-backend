package domain

import (
	"context"
)

type Category struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
	UserID    string `json:"userId,omitempty"`
}

type CategoryFilter struct {
	Search string
	Page   int
	Limit  int
}

type PaginatedCategories struct {
	Data       []Category `json:"data"`
	Total      int        `json:"total"`
	Page       int        `json:"page"`
	Limit      int        `json:"limit"`
	TotalPages int        `json:"totalPages"`
}

type CategoryRepository interface {
	FetchAll(ctx context.Context, userID string, filter CategoryFilter) (*PaginatedCategories, error)
	GetByID(ctx context.Context, userID, categoryID string) (*Category, error)
	FindByName(ctx context.Context, userID string, name string) (*Category, error)
	Create(ctx context.Context, userID string, category *Category) error
	Delete(ctx context.Context, userID, categoryID string) error
}

type CategoryService interface {
	GetCategories(ctx context.Context, userID string, filter CategoryFilter) (*PaginatedCategories, error)
	GetCategory(ctx context.Context, userID, categoryID string) (*Category, error)
	CreateCategory(ctx context.Context, userID string, name string) (*Category, bool, error)
	Delete(ctx context.Context, userID, categoryID string) error
}
