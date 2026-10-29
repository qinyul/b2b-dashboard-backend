package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/db"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/middleware"
	"github.com/qinyul/cash-flow-engine/b2b-dashboard-backend/pkg/response"
)

type Transaction struct {
	ID           string    `json:"id"`
	Date         string    `json:"date"` // YYYY-MM-DD
	CategoryID   string    `json:"categoryId"`
	CategoryName string    `json:"categoryName,omitempty"`
	Type         string    `json:"type"`
	Amount       int64     `json:"amount"`
	Description  string    `json:"description"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"createdAt,omitempty"`
}

// The actual business logic for transactions
func transactionLogic(w http.ResponseWriter, r *http.Request) {
	// 1. Extract the authenticated user from the context
	user, ok := r.Context().Value(middleware.UserContextKey).(*middleware.UserClaims)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Failed to retrieve user context")
		return
	}

	pool := db.GetPool()

	// 2. Begin a Postgres transaction to scope the RLS variable securely
	txDB, err := pool.Begin(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Database connection error")
		return
	}
	// Always rollback if uncommitted (e.g., panics or early returns)
	defer txDB.Rollback(r.Context())

	// 3. Set the user identity for Supabase RLS
	// is_local = true means it only applies to this specific transaction block
	claimsJSON := fmt.Sprintf(`{"sub": "%s"}`, user.Sub)
	_, err = txDB.Exec(r.Context(), "SELECT set_config('request.jwt.claims', $1, true)", claimsJSON)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to set RLS context")
		return
	}

	switch r.Method {
	case http.MethodGet:
		// Parse query parameters
		search := r.URL.Query().Get("search")
		txType := r.URL.Query().Get("type")
		categoryID := r.URL.Query().Get("categoryId")

		// Query execution (RLS ensures user only gets their own transactions)
		query := `
			SELECT t.id, t.date, t.category_id, c.name, t.type, t.amount, t.description, t.status 
			FROM transactions t
			LEFT JOIN categories c ON t.category_id = c.id
			WHERE 1=1
		`
		args := []interface{}{}
		argId := 1

		if txType != "" && txType != "all" {
			query += fmt.Sprintf(" AND t.type = $%d", argId)
			args = append(args, txType)
			argId++
		}
		if categoryID != "" && categoryID != "all" {
			query += fmt.Sprintf(" AND t.category_id = $%d", argId)
			args = append(args, categoryID)
			argId++
		}
		if search != "" {
			query += fmt.Sprintf(" AND t.description ILIKE $%d", argId)
			args = append(args, "%"+search+"%")
			argId++
		}

		query += " ORDER BY t.date DESC, t.created_at DESC LIMIT 50"

		rows, err := txDB.Query(r.Context(), query, args...)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to query transactions")
			return
		}
		defer rows.Close()

		var txs []Transaction
		for rows.Next() {
			var tx Transaction
			var date time.Time
			var catName *string // Use pointer in case category name is null

			if err := rows.Scan(&tx.ID, &date, &tx.CategoryID, &catName, &tx.Type, &tx.Amount, &tx.Description, &tx.Status); err != nil {
				continue
			}

			if catName != nil {
				tx.CategoryName = *catName
			}
			tx.Date = date.Format("2006-01-02")
			txs = append(txs, tx)
		}

		if txs == nil {
			txs = []Transaction{}
		}

		txDB.Commit(r.Context()) // Commit transaction
		response.JSON(w, http.StatusOK, txs)

	case http.MethodPost:
		var tx Transaction
		if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}

		if tx.CategoryID == "" {
			tx.CategoryID = "cat-other"
		}
		if tx.Status == "" {
			tx.Status = "cleared"
		}

		// Insert execution. We MUST pass user.Sub to user_id because the schema enforces it.
		query := `
			INSERT INTO transactions (id, date, category_id, type, amount, description, status, user_id) 
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`
		_, err = txDB.Exec(r.Context(), query, tx.ID, tx.Date, tx.CategoryID, tx.Type, tx.Amount, tx.Description, tx.Status, user.Sub)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to insert transaction")
			return
		}

		txDB.Commit(r.Context()) // Finalize insert
		response.JSON(w, http.StatusCreated, tx)

	default:
		response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Handler is the Vercel entrypoint. We apply CORS, then Auth, then Logic.
func Handler(w http.ResponseWriter, r *http.Request) {
	// 1. Always allow preflight requests to pass immediately without Auth
	if response.HandleOptions(w, r) {
		return
	}

	// 2. Wrap the core logic in the Auth middleware
	authenticatedHandler := middleware.RequireAuth(transactionLogic)

	// 3. Execute the chain
	authenticatedHandler.ServeHTTP(w, r)
}
