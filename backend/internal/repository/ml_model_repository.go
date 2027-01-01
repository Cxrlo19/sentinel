package repository

import (
	"context"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
)

type MLModelRepository struct {
	db DBTX
}

func NewMLModelRepository(
	db DBTX,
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

func (r *MLModelRepository) List(ctx context.Context, app string) ([]models.RegistryModel, error) {
	rows, err := r.db.Query(ctx, `SELECT id,application_id,version,algorithm,artifact_path,training_sample_count,evaluation_metrics,is_active,trained_at FROM ml_models WHERE application_id=$1 ORDER BY version DESC`, app)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]models.RegistryModel, 0)
	for rows.Next() {
		var v models.RegistryModel
		if err = rows.Scan(&v.ID, &v.ApplicationID, &v.Version, &v.Algorithm, &v.ArtifactPath, &v.TrainingSampleCount, &v.EvaluationMetrics, &v.IsActive, &v.TrainedAt); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
