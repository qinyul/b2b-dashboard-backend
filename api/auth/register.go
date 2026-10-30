package auth

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/service"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/middleware"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/response"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/validator"
)

func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	req.FullName = strings.TrimSpace(req.FullName)

	if err := validator.ValidateStruct(&req); err != nil {
		logger.FromContext(r.Context()).Error("Validation failed", "error", err.Error())
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	authSvc := service.NewAuthService()
	res, err := authSvc.Register(r.Context(), &req)
	if err != nil {
		logger.FromContext(r.Context()).Error("Registration failed", "error", err.Error())
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusCreated, res)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if response.HandleOptions(w, r) {
		return
	}
	middleware.Chain(handleRegister, middleware.TraceMiddleware, middleware.RequestLogger).ServeHTTP(w, r)
}
