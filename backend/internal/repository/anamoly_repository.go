package repository

import (
	"context"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
)

type AnomalyRepository struct {
	db DBTX
}

func NewAnomalyRepository(
	db DBTX,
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
			anomaly_score, application_id, observed_at
		)
		SELECT $1, $2, $3, application_id, timestamp FROM telemetry WHERE id = $1
		RETURNING id, telemetry_id, model_id,
		          anomaly_score, detected_at, application_id, observed_at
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
		&anomaly.DetectedAt, &anomaly.ApplicationID, &anomaly.ObservedAt,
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
			AND COALESCE(BOOL_OR(t.id = $3),FALSE)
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

func (r *AnomalyRepository) List(ctx context.Context, app string, limit int) ([]models.Anomaly, error) {
	rows, err := r.db.Query(ctx, `SELECT id,telemetry_id,model_id,anomaly_score,detected_at,application_id,observed_at FROM anomalies WHERE application_id=$1 ORDER BY observed_at DESC,id DESC LIMIT $2`, app, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]models.Anomaly, 0)
	for rows.Next() {
		var v models.Anomaly
		if err = rows.Scan(&v.ID, &v.TelemetryID, &v.ModelID, &v.AnomalyScore, &v.DetectedAt, &v.ApplicationID, &v.ObservedAt); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
