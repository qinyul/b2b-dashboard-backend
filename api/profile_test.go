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

const mockProfileUserID = "11111111-1111-1111-1111-111111111111"

func TestProfileCRUD_WithTestContainers(t *testing.T) {
	ctx := context.Background()

	// 1. SETUP JWKS & GENERATE TOKEN (Assuming these are in your testutils)
	_, privateKey := setupMockJWKS(t)
	testJWT := generateMockJWT(privateKey, mockProfileUserID)
	middleware.ResetJWKSForTest()

	// 2. SPIN UP POSTGRES CONTAINER
	t.Log("Starting Postgres TestContainer for Profiles...")
	pgContainer, err := postgres.Run(ctx,
		"docker.io/postgres:15-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("postgres"),
		testcontainers.WithWaitStrategy(
			wait.ForListeningPort("5432/tcp").WithStartupTimeout(20*time.Second),
		),
	)
	assert.NoError(t, err)

	defer func() {
		_ = pgContainer.Terminate(ctx)
	}()

	connStr, _ := pgContainer.ConnectionString(ctx, "sslmode=disable")
	os.Setenv("DATABASE_URL", connStr)
	db.ResetPoolForTest()

	// Ping loop for Colima port mapping
	var pool = db.GetPool()
	for attempts := 0; attempts < 10; attempts++ {
		if err = pool.Ping(ctx); err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	assert.NoError(t, err)

	// 3. INITIALIZE SCHEMA & MOCK DATA
	schemaDDL := `
		CREATE SCHEMA IF NOT EXISTS auth;
		CREATE TABLE IF NOT EXISTS auth.users (id UUID PRIMARY KEY);
		CREATE TABLE IF NOT EXISTS public.profiles (
			id UUID PRIMARY KEY REFERENCES auth.users(id) ON DELETE CASCADE,
			full_name VARCHAR(255),
			company_name VARCHAR(255),
			avatar_url TEXT,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
	`
	_, err = pool.Exec(ctx, schemaDDL)
	assert.NoError(t, err)

	// Insert Mock User & Profile
	_, err = pool.Exec(ctx, "INSERT INTO auth.users (id) VALUES ($1)", mockProfileUserID)
	assert.NoError(t, err)

	_, err = pool.Exec(ctx, "INSERT INTO public.profiles (id, full_name, company_name) VALUES ($1, $2, $3)",
		mockProfileUserID, "Initial Name", "Initial Company")
	assert.NoError(t, err)

	// ---------------------------------------------------------
	// 4. RUN HTTP TESTS
	// ---------------------------------------------------------

	t.Run("Get Profile", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
		req = withAuthHeader(req, testJWT)
		rr := httptest.NewRecorder()

		ProfileHandler(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var profile domain.Profile
		json.NewDecoder(rr.Body).Decode(&profile)

		assert.Equal(t, "Initial Name", profile.FullName)
		assert.Equal(t, "Initial Company", profile.CompanyName)
	})

	t.Run("Update Profile", func(t *testing.T) {
		payload := domain.Profile{
			FullName:    "Updated Name",
			CompanyName: "CODE.ID",
			AvatarURL:   "https://example.com/avatar.jpg",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPut, "/api/profile", bytes.NewBuffer(body))
		req = withAuthHeader(req, testJWT)
		rr := httptest.NewRecorder()

		ProfileHandler(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
	})

	t.Run("Verify Update Persisted", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
		req = withAuthHeader(req, testJWT)
		rr := httptest.NewRecorder()

		ProfileHandler(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var profile domain.Profile
		json.NewDecoder(rr.Body).Decode(&profile)

		assert.Equal(t, "Updated Name", profile.FullName)
		assert.Equal(t, "CODE.ID", profile.CompanyName)
		assert.Equal(t, "https://example.com/avatar.jpg", profile.AvatarURL)
	})
}
