package repository

import (
	"context"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ApplicationRepository struct {
	db *pgxpool.Pool
}

func NewApplicationRepository(db *pgxpool.Pool) *ApplicationRepository {
	return &ApplicationRepository{db: db}
}

func (r *ApplicationRepository) Create(
	ctx context.Context,
	req models.CreateApplicationRequest,
) (*models.Application, error) {

	query := `
		INSERT INTO applications (name, description)
		VALUES ($1, $2)
		RETURNING id, name, description, is_active,
		          created_at, updated_at
	`

	var app models.Application

	err := r.db.QueryRow(
		ctx,
		query,
		req.Name,
		req.Description,
	).Scan(
		&app.ID,
		&app.Name,
		&app.Description,
		&app.IsActive,
		&app.CreatedAt,
		&app.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &app, nil
}

func (r *ApplicationRepository) GetAll(
	ctx context.Context,
) ([]models.Application, error) {

	query := `
		SELECT id, name, description, is_active,
		       created_at, updated_at
		FROM applications
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	applications := make([]models.Application, 0)

	for rows.Next() {
		var app models.Application

		err := rows.Scan(
			&app.ID,
			&app.Name,
			&app.Description,
			&app.IsActive,
			&app.CreatedAt,
			&app.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		applications = append(applications, app)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return applications, nil
}

func (r *ApplicationRepository) GetByID(
	ctx context.Context,
	id string,
) (*models.Application, error) {

	query := `
		SELECT id, name, description, is_active,
		       created_at, updated_at
		FROM applications
		WHERE id = $1
	`

	var app models.Application

	err := r.db.QueryRow(ctx, query, id).Scan(
		&app.ID,
		&app.Name,
		&app.Description,
		&app.IsActive,
		&app.CreatedAt,
		&app.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &app, nil
}

func (r *ApplicationRepository) Update(
	ctx context.Context,
	id string,
	req models.UpdateApplicationRequest,
) (*models.Application, error) {

	query := `
		UPDATE applications
		SET
			name = COALESCE($1, name),
			description = COALESCE($2, description),
			is_active = COALESCE($3, is_active),
			updated_at = NOW()
		WHERE id = $4
		RETURNING id, name, description, is_active,
		          created_at, updated_at
	`

	var app models.Application

	err := r.db.QueryRow(
		ctx,
		query,
		req.Name,
		req.Description,
		req.IsActive,
		id,
	).Scan(
		&app.ID,
		&app.Name,
		&app.Description,
		&app.IsActive,
		&app.CreatedAt,
		&app.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &app, nil
}
