package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/db"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/middleware"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

const mockCategoryUserID = "00000000-0000-0000-0000-000000000002"
const mockDefaultCatID = "cat-default-operational"

func TestCategoriesCRUD_WithTestContainers(t *testing.T) {
	ctx := context.Background()
	_, privateKey := setupMockJWKS(t)
	testJWT := generateMockJWT(privateKey, mockCategoryUserID)
	middleware.ResetJWKSForTest()

	t.Log("Starting Postgres TestContainer for Categories...")
	pgContainer, err := postgres.Run(ctx,
		"docker.io/postgres:15-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("5432/tcp").WithStartupTimeout(20*time.Second),
		),
	)
	if err != nil {
		t.Skipf("Skipping integration test; Docker container not available: %v", err)
		return
	}

	defer func() {
		_ = pgContainer.Terminate(ctx)
	}()

	connStr, _ := pgContainer.ConnectionString(ctx, "sslmode=disable")
	os.Setenv("DATABASE_URL", connStr)
	db.ResetPoolForTest()

	pool := db.GetPool()

	schemaDDL := `
		CREATE SCHEMA IF NOT EXISTS auth;

		CREATE TABLE IF NOT EXISTS auth.users (
			id UUID PRIMARY KEY
		);

		CREATE OR REPLACE FUNCTION public.generate_category_id()
		RETURNS text
		LANGUAGE sql
		AS $$
		  SELECT 'cat-' || replace(gen_random_uuid()::text, '-', '');
		$$;

		CREATE TABLE IF NOT EXISTS categories (
			id VARCHAR(50) PRIMARY KEY DEFAULT public.generate_category_id(),
			name VARCHAR(255) NOT NULL,
			is_default BOOLEAN DEFAULT FALSE,
			user_id UUID REFERENCES auth.users(id) ON DELETE CASCADE
		);
	`
	if _, err := pool.Exec(ctx, schemaDDL); err != nil {
		t.Fatalf("Failed to execute DDL: %v", err)
	}

	if _, err := pool.Exec(ctx, "INSERT INTO auth.users (id) VALUES ($1) ON CONFLICT DO NOTHING", mockCategoryUserID); err != nil {
		t.Fatalf("Failed to insert mock user: %v", err)
	}

	if _, err := pool.Exec(ctx, "INSERT INTO categories (id, name, is_default, user_id) VALUES ($1, 'Operational', true, NULL) ON CONFLICT DO NOTHING", mockDefaultCatID); err != nil {
		t.Fatalf("Failed to insert default category: %v", err)
	}

	// 1. POST /api/categories - Create Custom Category
	var createdCat domain.Category
	{
		body, _ := json.Marshal(map[string]string{
			"name": "Custom Marketing",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/categories", bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+testJWT)
		w := httptest.NewRecorder()

		CategoryHandler(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)

		err := json.Unmarshal(w.Body.Bytes(), &createdCat)
		assert.NoError(t, err)
		assert.NotEmpty(t, createdCat.ID)
		assert.Equal(t, "Custom Marketing", createdCat.Name)
		assert.False(t, createdCat.IsDefault)
	}

	// 2. POST /api/categories - Submit Duplicate Default Category (e.g. "operational") -> Returns 200 OK + existing default
	{
		body, _ := json.Marshal(map[string]string{
			"name": "operational",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/categories", bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+testJWT)
		w := httptest.NewRecorder()

		CategoryHandler(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var existingDefault domain.Category
		err := json.Unmarshal(w.Body.Bytes(), &existingDefault)
		assert.NoError(t, err)
		assert.Equal(t, mockDefaultCatID, existingDefault.ID)
		assert.Equal(t, "Operational", existingDefault.Name)
		assert.True(t, existingDefault.IsDefault)
	}

	// 3. POST /api/categories - Submit Duplicate Custom Category (e.g. "CUSTOM MARKETING") -> Returns 200 OK + existing custom
	{
		body, _ := json.Marshal(map[string]string{
			"name": "CUSTOM MARKETING",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/categories", bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+testJWT)
		w := httptest.NewRecorder()

		CategoryHandler(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var existingCustom domain.Category
		err := json.Unmarshal(w.Body.Bytes(), &existingCustom)
		assert.NoError(t, err)
		assert.Equal(t, createdCat.ID, existingCustom.ID)
		assert.Equal(t, "Custom Marketing", existingCustom.Name)
		assert.False(t, existingCustom.IsDefault)
	}

	// 4. DELETE /api/categories?id=mockDefaultCatID - Attempt to delete default category (Must fail)
	{
		req := httptest.NewRequest(http.MethodDelete, "/api/categories?id="+mockDefaultCatID, nil)
		req.Header.Set("Authorization", "Bearer "+testJWT)
		w := httptest.NewRecorder()

		CategoryHandler(w, req)
		assert.Equal(t, http.StatusForbidden, w.Code)
	}

	// 5. DELETE /api/categories?id=createdCat.ID - Delete custom category (Must succeed)
	{
		req := httptest.NewRequest(http.MethodDelete, "/api/categories?id="+createdCat.ID, nil)
		req.Header.Set("Authorization", "Bearer "+testJWT)
		w := httptest.NewRecorder()

		CategoryHandler(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	}

	// 6. Verify custom category is gone
	{
		req := httptest.NewRequest(http.MethodGet, "/api/categories?id="+createdCat.ID, nil)
		req.Header.Set("Authorization", "Bearer "+testJWT)
		w := httptest.NewRecorder()

		CategoryHandler(w, req)
		assert.Equal(t, http.StatusNotFound, w.Code)
	}
}
