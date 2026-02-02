package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Master-Longhord/gopherpay/internal/db"
	"github.com/Master-Longhord/gopherpay/internal/util"
)

type renewAccessTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type renewAccessTokenResponse struct {
	AccessToken          string    `json:"access_token"`
	AccessTokenExpiresAt time.Time `json:"access_token_expires_at"`
}

func RenewAccessToken(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req renewAccessTokenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		refreshPayload, err := util.VerifyToken(req.RefreshToken)
		if err != nil {
			http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
			return
		}

		session, err := store.GetSession(r.Context(), refreshPayload.ID)
		if err != nil {
			if err == sql.ErrNoRows {
				http.Error(w, "Session not found", http.StatusNotFound)
				return
			}
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		if session.IsBlocked {
			http.Error(w, "Session is blocked", http.StatusUnauthorized)
			return
		}

		if session.Username != refreshPayload.Username {
			http.Error(w, "Incorrect session user", http.StatusUnauthorized)
			return
		}

		if session.RefreshToken != req.RefreshToken {
			http.Error(w, "Mismatched session token", http.StatusUnauthorized)
			return
		}

		if time.Now().After(session.ExpiresAt) {
			http.Error(w, "Expired session", http.StatusUnauthorized)
			return
		}

		accessToken, accessPayload, err := util.CreateToken(refreshPayload.Username, 15*time.Minute)
		if err != nil {
			http.Error(w, "Failed to create access token", http.StatusInternalServerError)
			return
		}

		resp := renewAccessTokenResponse{
			AccessToken:          accessToken,
			AccessTokenExpiresAt: accessPayload.ExpiredAt,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}
