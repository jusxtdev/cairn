package projects

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepository struct {
	Db *pgxpool.Pool
}


type CreateProjectInput struct {
	Title       string
	Description string
	Deadline    *time.Time
	ProjectStatus ProjectStatus
	UserId      string
}
func (r *ProjectRepository) CreateProject(ctx context.Context, input CreateProjectInput) error {
	query := `
	INSERT INTO projects (title, description, deadline, project_status, user_id)
	VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.Db.Exec(
		ctx,
		query,
		input.Title,
		input.Description,
		input.Deadline,
		input.ProjectStatus,
		input.UserId,
	)
	return err
}