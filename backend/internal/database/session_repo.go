package database

import (
	"context"
	"fmt"
	//"go/token"
	"time"

	//"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SeshData struct {
	UserId    string
	TokenHash string
	ExpiresAt time.Time
}

func CreateSession(ctx context.Context, pool *pgxpool.Pool, Sd SeshData) error {
	_, err := pool.Exec(ctx, `
	 INSERT INTO sessions (user_id,token_hash,expires_at)
	 VALUES ($1,$2,$3)
	`, Sd.UserId, Sd.TokenHash, Sd.ExpiresAt)
	if err != nil {
		return fmt.Errorf("create session %w", err)
	}

	return nil
}

func GetSessionUser(ctx context.Context, pool *pgxpool.Pool, tokenHash string) (string, error) {
	var userID string

	err := pool.QueryRow(ctx, `
		SELECT user_id
		FROM sessions
		WHERE token_hash = $1 AND expires_at > NOW() AND revoked_at is NULL
	`, tokenHash).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("get session user %w", err)
	}

	return userID, nil
}

func RevokeSession(ctx context.Context, pool *pgxpool.Pool, tokenHash string) error {
	_, err := pool.Exec(ctx, `
	  UPDATE sessions
	  SET revoked_at = NOW()
	  WHERE token_hash = $1 AND revoked_at IS NULL  
	`, tokenHash)
	if err != nil {
		return fmt.Errorf("revoked session %w", err)
	}

	return nil
}
