package handler

import (
	"encoding/json"
	"net/http"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/repository"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/service"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/middleware"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/response"
)

func handleProfile(w http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())
	user, _ := r.Context().Value(middleware.UserContextKey).(*middleware.UserClaims)

	// Assume ProfileService is wired via a DB pool in production
	profileSvc := service.NewProfileService(repository.NewProfileRepository())

	switch r.Method {
	case http.MethodGet:
		profile, err := profileSvc.GetProfile(r.Context(), user.Sub)
		if err != nil {
			log.Error("Profile fetch failed", "error", err.Error())
			response.Error(w, http.StatusInternalServerError, "Failed to fetch profile")
			return
		}
		response.JSON(w, http.StatusOK, profile)

	case http.MethodPut:
		var req domain.Profile
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid payload")
			return
		}

		if err := profileSvc.UpdateProfile(r.Context(), user.Sub, &req); err != nil {
			log.Error("Profile update failed", "error", err.Error())
			response.Error(w, http.StatusInternalServerError, "Failed to update profile")
			return
		}
		response.JSON(w, http.StatusOK, map[string]string{"status": "success"})

	default:
		response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	if response.HandleOptions(w, r) {
		return
	}
	middleware.Chain(handleProfile, middleware.TraceMiddleware, middleware.RequestLogger, middleware.RequireAuth).ServeHTTP(w, r)
}
