package repository

import (
	"context"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AlertRepository struct {
	db *pgxpool.Pool
}

func NewAlertRepository(
	db *pgxpool.Pool,
) *AlertRepository {
	return &AlertRepository{db: db}
}

func (r *AlertRepository) Create(
	ctx context.Context,
	req models.CreateAlertRequest,
) (*models.Alert, error) {

	query := `
		INSERT INTO alerts (
			anomaly_id,
			application_id,
			severity,
			message,
			status
		)
		VALUES ($1, $2, $3, $4, 'open')
		ON CONFLICT DO NOTHING
		RETURNING id, anomaly_id, application_id,
		          status, severity, message,
		          created_at, acknowledged_at, resolved_at
	`

	var alert models.Alert

	err := r.db.QueryRow(
		ctx,
		query,
		req.AnomalyID,
		req.ApplicationID,
		req.Severity,
		req.Message,
	).Scan(
		&alert.ID,
		&alert.AnomalyID,
		&alert.ApplicationID,
		&alert.Status,
		&alert.Severity,
		&alert.Message,
		&alert.CreatedAt,
		&alert.AcknowledgedAt,
		&alert.ResolvedAt,
	)

	if err != nil {
		return nil, err
	}

	return &alert, nil
}

func (r *AlertRepository) HasActiveAlert(
	ctx context.Context,
	applicationID string,
) (bool, error) {

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM alerts
			WHERE application_id = $1
			  AND status IN ('open', 'acknowledged')
		)
	`

	var exists bool

	err := r.db.QueryRow(
		ctx,
		query,
		applicationID,
	).Scan(&exists)

	return exists, err
}
