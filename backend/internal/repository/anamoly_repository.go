package repository

import (
	"context"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AnomalyRepository struct {
	db *pgxpool.Pool
}

func NewAnomalyRepository(
	db *pgxpool.Pool,
) *AnomalyRepository {
	return &AnomalyRepository{db: db}
}

func (r *AnomalyRepository) Create(
	ctx context.Context,
	req models.CreateAnomalyRequest,
) (*models.Anomaly, error) {

	query := `
		INSERT INTO anomalies (
			telemetry_id,
			model_id,
			anomaly_score
		)
		VALUES ($1, $2, $3)
		RETURNING id, telemetry_id, model_id,
		          anomaly_score, detected_at
	`

	var anomaly models.Anomaly

	err := r.db.QueryRow(
		ctx,
		query,
		req.TelemetryID,
		req.ModelID,
		req.AnomalyScore,
	).Scan(
		&anomaly.ID,
		&anomaly.TelemetryID,
		&anomaly.ModelID,
		&anomaly.AnomalyScore,
		&anomaly.DetectedAt,
	)

	if err != nil {
		return nil, err
	}

	return &anomaly, nil
}

func (r *AnomalyRepository) HasConsecutiveAnomalies(
	ctx context.Context,
	applicationID string,
	modelID string,
	telemetryID int64,
) (bool, error) {

	query := `
		WITH recent_telemetry AS (
			SELECT id
			FROM telemetry
			WHERE application_id = $1
			ORDER BY timestamp DESC, id DESC
			LIMIT 3
		)
		SELECT
			COUNT(*) = 3
			AND COUNT(a.id) = 3
			AND MAX(t.id) = $3
		FROM recent_telemetry t
		LEFT JOIN anomalies a
			ON t.id = a.telemetry_id
			AND a.model_id = $2
	`

	var consecutive bool

	err := r.db.QueryRow(
		ctx,
		query,
		applicationID,
		modelID,
		telemetryID,
	).Scan(&consecutive)

	return consecutive, err
}
