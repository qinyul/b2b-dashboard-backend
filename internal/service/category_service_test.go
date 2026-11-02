package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockCategoryRepository struct {
	mock.Mock
}

func (m *mockCategoryRepository) FetchAll(ctx context.Context, userID string, filter domain.CategoryFilter) (*domain.PaginatedCategories, error) {
	args := m.Called(ctx, userID, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.PaginatedCategories), args.Error(1)
}

func (m *mockCategoryRepository) GetByID(ctx context.Context, userID, categoryID string) (*domain.Category, error) {
	args := m.Called(ctx, userID, categoryID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Category), args.Error(1)
}

func (m *mockCategoryRepository) FindByName(ctx context.Context, userID string, name string) (*domain.Category, error) {
	args := m.Called(ctx, userID, name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Category), args.Error(1)
}

func (m *mockCategoryRepository) Create(ctx context.Context, userID string, category *domain.Category) error {
	args := m.Called(ctx, userID, category)
	return args.Error(0)
}

func (m *mockCategoryRepository) Delete(ctx context.Context, userID, categoryID string) error {
	args := m.Called(ctx, userID, categoryID)
	return args.Error(0)
}

func TestCategoryService_Delete_CustomCategorySuccess(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	svc := service.NewCategoryService(mockRepo)
	ctx := context.Background()

	customCategory := &domain.Category{
		ID:        "cat-custom-1",
		Name:      "Supplies",
		IsDefault: false,
		UserID:    "user-123",
	}

	mockRepo.On("GetByID", ctx, "user-123", "cat-custom-1").Return(customCategory, nil)
	mockRepo.On("Delete", ctx, "user-123", "cat-custom-1").Return(nil)

	err := svc.Delete(ctx, "user-123", "cat-custom-1")
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestCategoryService_Delete_DefaultCategoryBlocked(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	svc := service.NewCategoryService(mockRepo)
	ctx := context.Background()

	defaultCategory := &domain.Category{
		ID:        "cat-default-1",
		Name:      "Operational",
		IsDefault: true,
		UserID:    "",
	}

	mockRepo.On("GetByID", ctx, "user-123", "cat-default-1").Return(defaultCategory, nil)

	err := svc.Delete(ctx, "user-123", "cat-default-1")
	assert.Error(t, err)
	assert.Equal(t, "cannot delete default category", err.Error())
	mockRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything, mock.Anything)
}

func TestCategoryService_Delete_NotFound(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	svc := service.NewCategoryService(mockRepo)
	ctx := context.Background()

	mockRepo.On("GetByID", ctx, "user-123", "nonexistent").Return(nil, errors.New("category not found"))

	err := svc.Delete(ctx, "user-123", "nonexistent")
	assert.Error(t, err)
	assert.Equal(t, "category not found", err.Error())
	mockRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything, mock.Anything)
}

func TestCategoryService_CreateCategory_NewCategory(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	svc := service.NewCategoryService(mockRepo)
	ctx := context.Background()

	mockRepo.On("FindByName", ctx, "user-123", "Marketing").Return(nil, nil)
	mockRepo.On("Create", ctx, "user-123", mock.MatchedBy(func(cat *domain.Category) bool {
		return cat.Name == "Marketing" && cat.UserID == "user-123" && !cat.IsDefault
	})).Run(func(args mock.Arguments) {
		cat := args.Get(2).(*domain.Category)
		cat.ID = "cat-new-1"
	}).Return(nil)

	cat, wasCreated, err := svc.CreateCategory(ctx, "user-123", "  Marketing  ")
	assert.NoError(t, err)
	assert.True(t, wasCreated)
	assert.Equal(t, "cat-new-1", cat.ID)
	assert.Equal(t, "Marketing", cat.Name)
	mockRepo.AssertExpectations(t)
}

func TestCategoryService_CreateCategory_DuplicateDefaultCategory(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	svc := service.NewCategoryService(mockRepo)
	ctx := context.Background()

	defaultCat := &domain.Category{
		ID:        "cat-default-operational",
		Name:      "Operational",
		IsDefault: true,
		UserID:    "",
	}

	mockRepo.On("FindByName", ctx, "user-123", "operational").Return(defaultCat, nil)

	cat, wasCreated, err := svc.CreateCategory(ctx, "user-123", "operational")
	assert.NoError(t, err)
	assert.False(t, wasCreated)
	assert.Equal(t, "cat-default-operational", cat.ID)
	assert.True(t, cat.IsDefault)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
}

func TestCategoryService_CreateCategory_DuplicateCustomCategory(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	svc := service.NewCategoryService(mockRepo)
	ctx := context.Background()

	existingCustomCat := &domain.Category{
		ID:        "cat-custom-transport",
		Name:      "Transport",
		IsDefault: false,
		UserID:    "user-123",
	}

	mockRepo.On("FindByName", ctx, "user-123", "TRANSPORT").Return(existingCustomCat, nil)

	cat, wasCreated, err := svc.CreateCategory(ctx, "user-123", "TRANSPORT")
	assert.NoError(t, err)
	assert.False(t, wasCreated)
	assert.Equal(t, "cat-custom-transport", cat.ID)
	assert.Equal(t, "Transport", cat.Name)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
}

func TestCategoryService_CreateCategory_EmptyNameValidation(t *testing.T) {
	mockRepo := new(mockCategoryRepository)
	svc := service.NewCategoryService(mockRepo)
	ctx := context.Background()

	cat, wasCreated, err := svc.CreateCategory(ctx, "user-123", "   ")
	assert.Error(t, err)
	assert.False(t, wasCreated)
	assert.Nil(t, cat)
	assert.Equal(t, "category name is required", err.Error())
	mockRepo.AssertNotCalled(t, "FindByName", mock.Anything, mock.Anything, mock.Anything)
	mockRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
}
