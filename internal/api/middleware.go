package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/Master-Longhord/gopherpay/internal/util"
)

type contextKey string

const authorizationPayloadKey contextKey = "authorization_payload"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Get the Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header is missing", http.StatusUnauthorized)
			return
		}

		fields := strings.Fields(authHeader)
		if len(fields) < 2 || strings.ToLower(fields[0]) != "bearer" {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		accessToken := fields[1]
		username, err := util.VerifyToken(accessToken)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), authorizationPayloadKey, username)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetAuthorizedUser(ctx context.Context) string {
	payload := ctx.Value(authorizationPayloadKey)
	if payload == nil {
		return ""
	}

	username, ok := payload.(string)
	if !ok {
		return ""
	}
	return username
}
