package repository

import (
	"context"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MLModelRepository struct {
	db *pgxpool.Pool
}

func NewMLModelRepository(
	db *pgxpool.Pool,
) *MLModelRepository {
	return &MLModelRepository{db: db}
}

func (r *MLModelRepository) GetActiveByApplicationID(
	ctx context.Context,
	applicationID string,
) (*models.MLModel, error) {

	query := `
		SELECT id, application_id, version,
		       artifact_path, is_active
		FROM ml_models
		WHERE application_id = $1
		  AND is_active = TRUE
	`

	var model models.MLModel

	err := r.db.QueryRow(
		ctx,
		query,
		applicationID,
	).Scan(
		&model.ID,
		&model.ApplicationID,
		&model.Version,
		&model.ArtifactPath,
		&model.IsActive,
	)

	if err != nil {
		return nil, err
	}

	return &model, nil
}
