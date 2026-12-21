package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/migz-0day/tasktrail/backend/internal/models"
)

func GetUsers(ctx context.Context, pool *pgxpool.Pool) ([]models.User, error) {
	rows, err := pool.Query(ctx, `
	SELECT id,full_name,email,role,status,created_at
	FROM users
	ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]models.User, 0)

	for rows.Next() {
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.FullName,
			&user.Email,
			&user.Role,
			&user.Status,
			&user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

type CreateUserInput struct {
	FullName     string
	Email        string
	PasswordHash string
}

func CreateUser(ctx context.Context, pool *pgxpool.Pool, input CreateUserInput) (models.User, error) {
	var user models.User

	err := pool.QueryRow(ctx, `
	 INSERT INTO users (full_name,email,password_hash)
	 VALUES ($1,$2,$3)
	 RETURNING id,full_name,email,role,status,created_at
	`, input.FullName, input.Email, input.PasswordHash).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.Role,
		&user.Status,
		&user.CreatedAt,
	)
	if err != nil {
		return models.User{}, fmt.Errorf("created user: %w", err)
	}

	return user, nil
}

type userCred struct {
	User         models.User
	PasswordHash string
}

func GetUserByemail(ctx context.Context, pool *pgxpool.Pool, email string) (userCred, error) {
	var credentials userCred

	err := pool.QueryRow(ctx, `
	 SELECT id,full_name,email,role,status,created_at,password_hash
	 FROM users
	 WHERE LOWER(email) = LOWER($1)
	`, email).Scan(
		&credentials.User.ID,
		&credentials.User.FullName,
		&credentials.User.Email,
		&credentials.User.Role,
		&credentials.User.Status,
		&credentials.User.CreatedAt,
		&credentials.PasswordHash,
	)
	if err != nil {
		return userCred{}, fmt.Errorf("get user by email %w", err)
	}
	return credentials, nil
}

func GetUserByID(ctx context.Context, pool *pgxpool.Pool, userID string) (models.User, error) {
	var user models.User

	err := pool.QueryRow(ctx, `
	 SELECT id,full_name,email,role,status,created_at
	 FROM users
	 WHERE id = $1
	`, userID).Scan(
		&user.ID,
		&user.FullName,
		&user.Email,
		&user.Role,
		&user.Status,
		&user.CreatedAt,
	)
	if err != nil {
		return models.User{}, fmt.Errorf("get user by ID %w", err)
	}

	return user, nil
}
