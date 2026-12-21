package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/migz-0day/tasktrail/backend/internal/models"
)

type CreateProjInput struct {
	UserID      string
	Name        string
	Description string
	StartDate   *time.Time
	DueDate     *time.Time
}

func CreateProject(ctx context.Context, pool *pgxpool.Pool, input CreateProjInput) (models.Project, error) {
	var project models.Project

	err := pool.QueryRow(ctx, `
	 INSERT INTO projects (user_id,name,description,start_date,due_date)
	 Values ($1,$2,$3,$4,$5)
	 RETURNING id,name, COALESCE(description,''),status,start_date,due_date,created_at,updated_at
	`, input.UserID, input.Name, input.Description, input.StartDate, input.DueDate).Scan(
		&project.ID,
		&project.Name,
		&project.Description,
		&project.Status,
		&project.StartDate,
		&project.DueDate,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		return models.Project{}, fmt.Errorf("create project %w", err)
	}

	return project, nil
}

func GetProjects(ctx context.Context, pool *pgxpool.Pool, userID string) ([]models.Project, error) {
	rows, err := pool.Query(ctx, `
	 SELECT id,name,COALESCE(description,''),status,start_date,due_date,created_at,updated_at
	 FROM projects
	 WHERE user_id = $1
	 ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("get projects %w", err)
	}
	defer rows.Close()

	projects := make([]models.Project, 0)

	for rows.Next() {
		var project models.Project

		err := rows.Scan(
			&project.ID,
			&project.Name,
			&project.Description,
			&project.Status,
			&project.StartDate,
			&project.DueDate,
			&project.CreatedAt,
			&project.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan project %w", err)
		}
		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("interate projects %w", err)
	}
	return projects, nil

}

type UpdateProjinput struct {
	ProjectID   string
	UserID      string
	Name        string
	Description string
	Status      string
}

func UpdateProject(ctx context.Context, pool *pgxpool.Pool, input UpdateProjinput) (models.Project, error) {
	var project models.Project

	err := pool.QueryRow(ctx, `
		UPDATE projects
		SET name = $1,description = $2,status = $3,updated_at = NOW()
		WHERE id = $4 AND user_id = $5
		RETURNING id,name,COALESCE(description,''),status,start_date,due_date,created_at,updated_at,
	`, input.Name, input.Description, input.Status, input.ProjectID, input.UserID).Scan(
		&project.ID,
		&project.Name,
		&project.Description,
		&project.Status,
		&project.StartDate,
		&project.DueDate,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		return models.Project{}, fmt.Errorf("update project %w", err)
	}

	return project, nil
}

func DeleteProject(ctx context.Context, pool *pgxpool.Pool, userID string, projectID string) error {
	cmdTag, err := pool.Exec(ctx, `
	 DELETE FROM projects 
	 WHERE id = $1 AND user_id = $2
	`, projectID, userID)
	if err != nil {
		return fmt.Errorf("delete project %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
