package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Master-Longhord/gopherpay/internal/db"
	"github.com/Master-Longhord/gopherpay/internal/util"
)

type transferRequest struct {
	FromAccountID int64  `json:"from_account_id"`
	ToAccountID   int64  `json:"to_account_id"`
	Amount        int64  `json:"amount"`
	Pin           string `json:"pin"`
}

func CreateTransfer(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req transferRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		fromAccount, err := store.GetAccount(r.Context(), req.FromAccountID)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Sender account not found", http.StatusNotFound)
				return
			}
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		authUsername := GetAuthorizedUser(r.Context())
		if fromAccount.Owner != authUsername {
			http.Error(w, "You can only send money from your own account", http.StatusUnauthorized)
			return
		}

		user, err := store.GetUser(r.Context(), authUsername)
		if err != nil {
			http.Error(w, "User profile not found", http.StatusInternalServerError)
			return
		}

		err = util.CheckPassword(req.Pin, user.HashedPin)
		if err != nil {
			http.Error(w, "Incorrect transaction PIN", http.StatusUnauthorized)
			return
		}

		toAccount, err := store.GetAccount(r.Context(), req.ToAccountID)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Receiver account not found", http.StatusNotFound)
				return
			}
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if fromAccount.Currency != toAccount.Currency {
			http.Error(w, "Currency mismatch: sender and receiver must use same currency", http.StatusBadRequest)
			return
		}

		if req.Amount <= 0 {
			http.Error(w, "Amount must be positive", http.StatusBadRequest)
			return
		}

		arg := db.TransferTxParams{
			FromAccountID: req.FromAccountID,
			ToAccountID:   req.ToAccountID,
			Amount:        req.Amount,
		}

		result, err := store.TransferTx(r.Context(), arg)
		if err != nil {
			http.Error(w, "Transfer failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func ListTransfers(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		accountID, _ := strconv.ParseInt(q.Get("account_id"), 10, 64)
		pageID, _ := strconv.ParseInt(q.Get("page_id"), 10, 32)
		pageSize, _ := strconv.ParseInt(q.Get("page_size"), 10, 32)

		if pageSize == 0 {
			pageSize = 10
		}
		if pageID == 0 {
			pageID = 1
		}

		authUsername := GetAuthorizedUser(r.Context())
		account, err := store.GetAccount(r.Context(), accountID)
		if err != nil || account.Owner != authUsername {
			http.Error(w, "Unauthorized to view these transactions", http.StatusUnauthorized)
			return
		}

		arg := db.ListTransfersParams{
			FromAccountID: accountID,
			Limit:         int32(pageSize),
			Offset:        int32((pageID - 1) * pageSize),
		}

		transfers, err := store.ListTransfers(r.Context(), arg)
		if err != nil {
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(transfers)
	}
}
