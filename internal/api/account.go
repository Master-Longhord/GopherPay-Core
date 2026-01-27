package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Master-Longhord/gopherpay/internal/db"
	"github.com/go-chi/chi/v5"
)

type createAccountRequest struct {
	Owner    string `json:"owner" validate:"required"`
	Currency string `json:"currency" validate:"required,currency"`
}

type depositRequest struct {
	Amount int64 `json:"amount" validate:"required,gt=0"`
}

func CreateAccount(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createAccountRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if err := validate.Struct(req); err != nil {
			http.Error(w, "Invalid currency: Supported are USD, NGN, EUR, GBP", http.StatusBadRequest)
			return
		}

		arg := db.CreateAccountParams{
			Owner:    req.Owner,
			Currency: req.Currency,
			Balance:  0,
		}

		account, err := store.CreateAccount(r.Context(), arg)
		if err != nil {
			http.Error(w, "DB Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(account)
	}
}

func GetAccount(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")

		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil || id <= 0 {
			http.Error(w, "Invalid account ID", http.StatusBadRequest)
			return
		}

		account, err := store.GetAccount(r.Context(), id)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Account not found", http.StatusNotFound)
				return
			}
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// SECURITY: Ensure user owns this account
		authUsername := GetAuthorizedUser(r.Context())
		if account.Owner != authUsername {
			http.Error(w, "Unauthorized access to account", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(account)
	}
}

func DepositMoney(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.Error(w, "Invalid account ID", http.StatusBadRequest)
			return
		}

		var req depositRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}

		if err := validate.Struct(req); err != nil {
			http.Error(w, "Deposit amount must be positive", http.StatusBadRequest)
			return
		}

		arg := db.AddAccountBalanceParams{
			ID:     id,
			Amount: req.Amount,
		}

		account, err := store.AddAccountBalance(r.Context(), arg)
		if err != nil {
			http.Error(w, "Deposit failed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(account)
	}
}
