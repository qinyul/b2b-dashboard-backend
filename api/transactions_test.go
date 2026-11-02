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
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

const mockUserID = "00000000-0000-0000-0000-000000000001"
const mockCategoryID = "test-cat-1"

func TestTransactionCRUD_WithTestContainers(t *testing.T) {
	ctx := context.Background()
	_, privateKey := setupMockJWKS(t)
	testJWT := generateMockJWT(privateKey, mockUserID)

	middleware.ResetJWKSForTest()
	// ---------------------------------------------------------
	// 1. SPIN UP POSTGRES CONTAINER
	// ---------------------------------------------------------
	t.Log("Starting Postgres TestContainer...")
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
		t.Fatalf("Failed to start postgres container: %v", err)
	}

	// Clean up container after test finishes
	defer func() {
		t.Log("Terminating Postgres TestContainer...")
		if err := pgContainer.Terminate(ctx); err != nil {
			t.Fatalf("Failed to terminate container: %v", err)
		}
	}()

	// ---------------------------------------------------------
	// 2. CONFIGURE DATABASE CONNECTION
	// ---------------------------------------------------------
	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("Failed to get connection string: %v", err)
	}

	// Inject the dynamic connection string into the environment so db.GetPool() picks it up
	os.Setenv("DATABASE_URL", connStr)
	db.ResetPoolForTest()

	// Ping loop for Colima port mapping
	pool := db.GetPool()
	for attempts := 0; attempts < 10; attempts++ {
		if err = pool.Ping(ctx); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}

	// ---------------------------------------------------------
	// 3. INITIALIZE SCHEMA & MOCK DATA (Because container is empty)
	// ---------------------------------------------------------
	schemaDDL := `
		CREATE SCHEMA IF NOT EXISTS auth;
		CREATE TABLE IF NOT EXISTS auth.users (id UUID PRIMARY KEY);

		CREATE TABLE IF NOT EXISTS categories (
			id VARCHAR(50) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			is_default BOOLEAN DEFAULT FALSE,
			user_id UUID REFERENCES auth.users(id) ON DELETE CASCADE
		);

		CREATE OR REPLACE FUNCTION public.generate_transaction_id()
		RETURNS text
		LANGUAGE sql
		AS $$
		  SELECT 'tx-' || replace(gen_random_uuid()::text, '-', '');
		$$;

		CREATE TABLE IF NOT EXISTS transactions (
			id VARCHAR(50) PRIMARY KEY DEFAULT public.generate_transaction_id(),
			date DATE NOT NULL,
			category_id VARCHAR(50) REFERENCES categories(id) ON DELETE SET NULL,
			type VARCHAR(20) CHECK (type IN ('income', 'expense')) NOT NULL,
			amount BIGINT NOT NULL,
			description TEXT,
			status VARCHAR(20) CHECK (status IN ('cleared', 'pending')) NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
			deleted_at TIMESTAMP WITH TIME ZONE DEFAULT NULL,
			user_id UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE
		);
	`
	if _, err := pool.Exec(ctx, schemaDDL); err != nil {
		t.Fatalf("Failed to execute DDL: %v", err)
	}

	// Run each insert as an individual statement when using args
	if _, err := pool.Exec(ctx, "INSERT INTO auth.users (id) VALUES ($1) ON CONFLICT DO NOTHING", mockUserID); err != nil {
		t.Fatalf("Failed to insert mock user: %v", err)
	}

	if _, err := pool.Exec(ctx, "INSERT INTO categories (id, name, is_default, user_id) VALUES ($1, 'Test Category', true, NULL) ON CONFLICT DO NOTHING", mockCategoryID); err != nil {
		t.Fatalf("Failed to insert mock category: %v", err)
	}

	// ---------------------------------------------------------
	// 4. RUN CRUD TESTS
	// ---------------------------------------------------------
	var createdTxID string

	t.Run("Create Transaction", func(t *testing.T) {
		payload := domain.Transaction{
			ID:          "tx-test-100",
			Date:        time.Now().Format("2006-01-02"),
			CategoryID:  mockCategoryID,
			Type:        "expense",
			Amount:      50000,
			Description: "Integration Test Expense",
			Status:      "cleared",
		}
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/transactions", bytes.NewBuffer(body))
		req = withAuthHeader(req, testJWT)

		rr := httptest.NewRecorder()
		TransactionHandler(rr, req)

		if rr.Code != http.StatusCreated {
			t.Fatalf("Expected status 201, got %d. Body: %s", rr.Code, rr.Body.String())
		}

		var resp domain.Transaction
		json.NewDecoder(rr.Body).Decode(&resp)
		createdTxID = resp.ID
	})

	t.Run("Get Transaction", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/transactions?id="+createdTxID, nil)
		req = withAuthHeader(req, testJWT)

		rr := httptest.NewRecorder()
		TransactionHandler(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", rr.Code)
		}

		var resp domain.Transaction
		json.NewDecoder(rr.Body).Decode(&resp)
		if resp.Amount != 50000 {
			t.Errorf("Expected Amount 50000, got %d", resp.Amount)
		}
	})

	t.Run("Update Transaction", func(t *testing.T) {
		payload := domain.Transaction{
			Date:        time.Now().Format("2006-01-02"),
			CategoryID:  mockCategoryID,
			Type:        "expense",
			Amount:      75000,
			Description: "Updated Test Expense",
			Status:      "cleared",
		}
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPut, "/api/transactions?id="+createdTxID, bytes.NewBuffer(body))
		req = withAuthHeader(req, testJWT)

		rr := httptest.NewRecorder()
		TransactionHandler(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", rr.Code)
		}

		var resp domain.Transaction
		json.NewDecoder(rr.Body).Decode(&resp)
		if resp.Amount != 75000 {
			t.Errorf("Expected updated Amount 75000, got %d", resp.Amount)
		}
	})

	t.Run("Soft Delete Transaction", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/api/transactions?id="+createdTxID, nil)
		req = withAuthHeader(req, testJWT)

		rr := httptest.NewRecorder()
		TransactionHandler(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected status 200, got %d", rr.Code)
		}
	})

	t.Run("Verify Soft Delete (Should Return 404)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/transactions?id="+createdTxID, nil)
		req = withAuthHeader(req, testJWT)

		rr := httptest.NewRecorder()
		TransactionHandler(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("Expected status 404 for soft-deleted record, got %d", rr.Code)
		}
	})
}
