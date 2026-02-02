package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Master-Longhord/gopherpay/internal/db"
	"github.com/Master-Longhord/gopherpay/internal/util"
	"github.com/google/uuid"
)

type createUserRequest struct {
	Username string `json:"username" validate:"required,alphanum"`
	Password string `json:"password" validate:"required,min=6"`
	Pin      string `json:"pin" validate:"required,len=4,numeric"`
	FullName string `json:"full_name" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
}

type userResponse struct {
	Username          string    `json:"username"`
	FullName          string    `json:"full_name"`
	Email             string    `json:"email"`
	PasswordChangedAt time.Time `json:"password_changed_at"`
	CreatedAt         time.Time `json:"created_at"`
}

type loginUserRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type loginUserResponse struct {
	SessionID             uuid.UUID    `json:"session_id"`
	AccessToken           string       `json:"access_token"`
	AccessTokenExpiresAt  time.Time    `json:"access_token_expires_at"`
	RefreshToken          string       `json:"refresh_token"`
	RefreshTokenExpiresAt time.Time    `json:"refresh_token_expires_at"`
	User                  userResponse `json:"user"`
}

func CreateUser(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req createUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid body", http.StatusBadRequest)
			return
		}

		if err := validate.Struct(req); err != nil {
			http.Error(w, "Validation failed: "+err.Error(), http.StatusBadRequest)
			return
		}

		hashedPassword, err := util.HashPassword(req.Password)
		if err != nil {
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}

		hashedPin, err := util.HashPassword(req.Pin)
		if err != nil {
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}

		arg := db.CreateUserParams{
			Username:       req.Username,
			HashedPassword: hashedPassword,
			HashedPin:      hashedPin,
			FullName:       req.FullName,
			Email:          req.Email,
		}

		user, err := store.CreateUser(r.Context(), arg)
		if err != nil {
			http.Error(w, "Could not create user (Username or Email might exist)", http.StatusForbidden)
			return
		}

		resp := userResponse{
			Username:          user.Username,
			FullName:          user.FullName,
			Email:             user.Email,
			PasswordChangedAt: user.PasswordChangedAt,
			CreatedAt:         user.CreatedAt,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

func LoginUser(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req loginUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid request", http.StatusBadRequest)
			return
		}

		if err := validate.Struct(req); err != nil {
			http.Error(w, "Username and Password are required", http.StatusBadRequest)
			return
		}

		user, err := store.GetUser(r.Context(), req.Username)
		if err != nil {
			http.Error(w, "User not found", http.StatusUnauthorized)
			return
		}

		err = util.CheckPassword(req.Password, user.HashedPassword)
		if err != nil {
			http.Error(w, "Incorrect password", http.StatusUnauthorized)
			return
		}

		accessToken, accessPayload, err := util.CreateToken(user.Username, 15*time.Minute)
		if err != nil {
			http.Error(w, "Failed to create access token", http.StatusInternalServerError)
			return
		}

		refreshToken, refreshPayload, err := util.CreateToken(user.Username, 24*7*time.Hour)
		if err != nil {
			http.Error(w, "Failed to create refresh token", http.StatusInternalServerError)
			return
		}

		session, err := store.CreateSession(r.Context(), db.CreateSessionParams{
			ID:           refreshPayload.ID,
			Username:     user.Username,
			RefreshToken: refreshToken,
			UserAgent:    r.UserAgent(),
			ClientIp:     r.RemoteAddr,
			IsBlocked:    false,
			ExpiresAt:    refreshPayload.ExpiredAt,
		})
		if err != nil {
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		resp := loginUserResponse{
			SessionID:             session.ID,
			AccessToken:           accessToken,
			AccessTokenExpiresAt:  accessPayload.ExpiredAt,
			RefreshToken:          refreshToken,
			RefreshTokenExpiresAt: refreshPayload.ExpiredAt,
			User: userResponse{
				Username:          user.Username,
				FullName:          user.FullName,
				Email:             user.Email,
				PasswordChangedAt: user.PasswordChangedAt,
				CreatedAt:         user.CreatedAt,
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}
