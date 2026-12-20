package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/migz-0day/tasktrail/backend/internal/models"
)

func GetUsers(ctx context.Context,pool *pgxpool.Pool)([]models.User,error){
	rows,err := pool.Query(ctx,`
	SELECT id,full_name,email,role,status,created_at
	FROM users
	ORDER BY created_at DESC
	`)
	if err != nil{
		return nil,err
	}
	defer rows.Close()

	 users := make([]models.User,0)

	for rows.Next(){
		var user models.User

		err := rows.Scan(
			&user.ID,
			&user.FullName,
			&user.Email,
			&user.Role,
			&user.Status,
			&user.CreatedAt,
		)
		if err != nil{
			return nil,err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil{
		return nil,err
	}
	return users,nil
}
