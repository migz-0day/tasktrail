package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/migz-0day/tasktrail/backend/internal/auth"
	"github.com/migz-0day/tasktrail/backend/internal/database"
)

type contextKey string

const userIDKey contextKey = "authenticatedUserID"

func RequireAuth(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			cookie, err := r.Cookie("tasktrail_sesh")
			if err != nil {
				http.Error(w, "authentication required", http.StatusUnauthorized)
				return
			}

			tokenHash := auth.HashToken(cookie.Value)

			userID, err := database.GetSessionUser(
				r.Context(),
				pool,
				tokenHash,
			)
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
				return
			}

			if err != nil {
				log.Printf("session verification failed %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(
				r.Context(),
				userIDKey,
				userID,
			)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(userIDKey).(string)

	return userID, ok
}
