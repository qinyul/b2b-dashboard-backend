package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/domain"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/repository"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/internal/service"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/db"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/logger"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/middleware"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/response"
)

// The actual business logic for categories
func categoryLogic(w http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())

	// 1. Extract the authenticated user from the context
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.UserClaims)
	if !ok {
		log.Error("Unauthorized: Missing user context")
		response.Error(w, http.StatusUnauthorized, "Failed to retrieve user context")
		return
	}

	pool := db.GetPool()
	repo := repository.NewCategoryRepository(pool)
	svc := service.NewCategoryService(repo)

	id := r.URL.Query().Get("id")

	switch r.Method {
	case http.MethodGet:
		if id != "" {
			cat, err := svc.GetCategory(r.Context(), user.Sub, id)
			if err != nil {
				response.Error(w, http.StatusNotFound, err.Error())
				return
			}
			response.JSON(w, http.StatusOK, cat)
			return
		}

		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 {
			page = 1
		}
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit < 1 {
			limit = 50
		}

		filter := domain.CategoryFilter{
			Search: r.URL.Query().Get("search"),
			Page:   page,
			Limit:  limit,
		}

		paginated, err := svc.GetCategories(r.Context(), user.Sub, filter)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to query categories")
			return
		}

		response.JSON(w, http.StatusOK, paginated.Data)

	case http.MethodPost:
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}

		cat, wasCreated, err := svc.CreateCategory(r.Context(), user.Sub, req.Name)
		if err != nil {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}

		if wasCreated {
			response.JSON(w, http.StatusCreated, cat)
		} else {
			response.JSON(w, http.StatusOK, cat)
		}

	case http.MethodDelete:
		if id == "" {
			response.Error(w, http.StatusBadRequest, "Missing category ID")
			return
		}

		if err := svc.Delete(r.Context(), user.Sub, id); err != nil {
			if err.Error() == "category not found" {
				response.Error(w, http.StatusNotFound, err.Error())
				return
			}
			if err.Error() == "cannot delete default category" {
				response.Error(w, http.StatusForbidden, err.Error())
				return
			}
			response.Error(w, http.StatusInternalServerError, err.Error())
			return
		}

		response.JSON(w, http.StatusOK, map[string]string{"message": "Category deleted successfully"})

	default:
		response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// CategoryHandler is the Vercel entrypoint. We apply CORS, then Auth, then Logic.
func CategoryHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Always allow preflight requests to pass immediately without Auth
	if response.HandleOptions(w, r) {
		return
	}

	chainedHandler := middleware.Chain(
		categoryLogic,
		middleware.TraceMiddleware,
		middleware.RequestLogger,
		middleware.RequireAuth,
	)

	chainedHandler.ServeHTTP(w, r)
}
