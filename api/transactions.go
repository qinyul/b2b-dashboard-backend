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

// The actual business logic for transactions
func transactionLogic(w http.ResponseWriter, r *http.Request) {
	log := logger.FromContext(r.Context())

	// 1. Extract the authenticated user from the context
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.UserClaims)
	if !ok {
		log.Error("Unauthorized: Missing user context")
		response.Error(w, http.StatusUnauthorized, "Failed to retrieve user context")
		return
	}

	pool := db.GetPool()
	repo := repository.NewTransactionRepository(pool)
	svc := service.NewTransactionService(repo)

	id := r.URL.Query().Get("id")

	switch r.Method {
	case http.MethodGet:
		if id != "" {
			tx, err := svc.GetTransaction(r.Context(), user.Sub, id)
			if err != nil {
				response.Error(w, http.StatusNotFound, err.Error())
				return
			}
			response.JSON(w, http.StatusOK, tx)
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

		filter := domain.TransactionFilter{
			Search:     r.URL.Query().Get("search"),
			Type:       r.URL.Query().Get("type"),
			CategoryID: r.URL.Query().Get("categoryId"),
			Page:       page,
			Limit:      limit,
		}

		paginated, err := svc.GetTransactions(r.Context(), user.Sub, filter)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to query transactions")
			return
		}
		response.JSON(w, http.StatusOK, paginated.Data)

	case http.MethodPost:
		var tx domain.Transaction
		if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}

		if err := svc.CreateTransaction(r.Context(), user.Sub, &tx); err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to insert transaction")
			return
		}

		response.JSON(w, http.StatusCreated, tx)

	case http.MethodPut:
		if id == "" {
			response.Error(w, http.StatusBadRequest, "Missing transaction ID")
			return
		}

		var tx domain.Transaction
		if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}
		tx.ID = id

		if err := svc.UpdateTransaction(r.Context(), user.Sub, &tx); err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to update transaction")
			return
		}

		response.JSON(w, http.StatusOK, tx)

	case http.MethodDelete:
		if id == "" {
			response.Error(w, http.StatusBadRequest, "Missing transaction ID")
			return
		}

		if err := svc.DeleteTransaction(r.Context(), user.Sub, id); err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to delete transaction")
			return
		}

		response.JSON(w, http.StatusOK, map[string]string{"message": "Transaction deleted successfully"})

	default:
		response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Handler is the Vercel entrypoint. We apply CORS, then Auth, then Logic.
func TransactionHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Always allow preflight requests to pass immediately without Auth
	if response.HandleOptions(w, r) {
		return
	}

	chainedHandler := middleware.Chain(
		transactionLogic,
		middleware.TraceMiddleware,
		middleware.RequestLogger,
		middleware.RequireAuth,
	)

	chainedHandler.ServeHTTP(w, r)
}
