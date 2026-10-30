package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/stretchr/testify/assert"
)

// setupMockSupabase spins up a local HTTP server that mimics Supabase Auth
func setupMockSupabase(t *testing.T) *httptest.Server {
	mux := http.NewServeMux()

	// Mock Signup Endpoint
	mux.HandleFunc("/auth/v1/signup", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{
			"access_token": "mock-jwt-token",
			"refresh_token": "mock-refresh-token",
			"user": {"id": "123", "email": "test@code.id"}
		}`))
	})

	// Mock Login Endpoint
	mux.HandleFunc("/auth/v1/token", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"access_token": "mock-jwt-token",
			"refresh_token": "mock-refresh-token",
			"user": {"id": "123", "email": "test@code.id"}
		}`))
	})

	server := httptest.NewServer(mux)

	// Force the AuthService to hit our mock server instead of the real Supabase
	os.Setenv("SUPABASE_URL", server.URL)
	os.Setenv("SUPABASE_ANON_KEY", "mock-anon-key")

	t.Cleanup(func() {
		server.Close()
	})

	return server
}

func TestAuthEndpoints(t *testing.T) {
	setupMockSupabase(t)

	t.Run("Register - Success", func(t *testing.T) {
		payload := domain.RegisterRequest{
			Email:    "test@code.id",
			Password: "securepassword123",
			FullName: "foo bar",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		// Call the Vercel handler
		RegisterHandler(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)

		var resp domain.AuthResponse
		json.NewDecoder(rr.Body).Decode(&resp)

		assert.Equal(t, "mock-jwt-token", resp.AccessToken)
		assert.Equal(t, "123", resp.User.ID)
	})

	t.Run("Register - Validation Failure", func(t *testing.T) {
		// Password is too short, FullName is missing
		payload := map[string]string{
			"email":    "bad-email",
			"password": "short",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		RegisterHandler(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.Contains(t, rr.Body.String(), "Password must be at least 8 characters")
		assert.Contains(t, rr.Body.String(), "FullName is required")
	})

	t.Run("Login - Success", func(t *testing.T) {
		payload := domain.LoginRequest{
			Email:    "test@code.id",
			Password: "securepassword123",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()

		LoginHandler(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)

		var resp domain.AuthResponse
		json.NewDecoder(rr.Body).Decode(&resp)
		assert.Equal(t, "mock-jwt-token", resp.AccessToken)
	})
}
