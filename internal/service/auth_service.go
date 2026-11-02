package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
)

type authService struct {
	baseURL    string
	anonKey    string
	httpClient *http.Client
}

func NewAuthService() domain.AuthService {
	return &authService{
		baseURL:    os.Getenv("SUPABASE_URL"),
		anonKey:    os.Getenv("SUPABASE_ANON_KEY"),
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *authService) doSupabaseRequest(ctx context.Context, method, endpoint string, payload any) (*domain.AuthResponse, error) {
	log := logger.FromContext(ctx)

	body, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, method, s.baseURL+endpoint, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", s.anonKey)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		log.Error("Supabase request failed", "error", err.Error())
		return nil, errors.New("authentication service unavailable")
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errResp map[string]any
		json.NewDecoder(resp.Body).Decode(&errResp)
		msg := "authentication failed"
		if desc, ok := errResp["error_description"].(string); ok {
			msg = desc
		} else if msgStr, ok := errResp["msg"].(string); ok {
			msg = msgStr
		}
		return nil, fmt.Errorf("%s", msg)
	}

	var authResp domain.AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return nil, errors.New("failed to parse auth response")
	}

	return &authResp, nil
}

func (s *authService) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.AuthResponse, error) {
	payload := map[string]any{
		"email":    req.Email,
		"password": req.Password,
		"data": map[string]string{
			"full_name": req.FullName,
		},
	}
	return s.doSupabaseRequest(ctx, http.MethodPost, "/auth/v1/signup", payload)
}

func (s *authService) Login(ctx context.Context, req *domain.LoginRequest) (*domain.AuthResponse, error) {
	payload := map[string]string{
		"email":    req.Email,
		"password": req.Password,
	}
	return s.doSupabaseRequest(ctx, http.MethodPost, "/auth/v1/token?grant_type=password", payload)
}
