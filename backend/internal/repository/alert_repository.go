package repository

import (
	"context"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
)

type AlertRepository struct {
	db DBTX
}

func NewAlertRepository(
	db DBTX,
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

func (r *AlertRepository) List(ctx context.Context, app string, limit int) ([]models.Alert, error) {
	rows, err := r.db.Query(ctx, `SELECT id,anomaly_id,application_id,status,severity,message,created_at,acknowledged_at,resolved_at FROM alerts WHERE application_id=$1 ORDER BY created_at DESC,id DESC LIMIT $2`, app, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]models.Alert, 0)
	for rows.Next() {
		var v models.Alert
		if err = rows.Scan(&v.ID, &v.AnomalyID, &v.ApplicationID, &v.Status, &v.Severity, &v.Message, &v.CreatedAt, &v.AcknowledgedAt, &v.ResolvedAt); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}

// Transition is atomic and idempotent; resolved alerts cannot be reopened.
func (r *AlertRepository) Transition(ctx context.Context, id int64, status string) (*models.Alert, error) {
	var v models.Alert
	err := r.db.QueryRow(ctx, `UPDATE alerts SET status=$2,
      acknowledged_at=CASE WHEN $2='acknowledged' THEN COALESCE(acknowledged_at,NOW()) ELSE acknowledged_at END,
      resolved_at=CASE WHEN $2='resolved' THEN COALESCE(resolved_at,NOW()) ELSE resolved_at END
      WHERE id=$1 AND (status=$2 OR status='open' OR (status='acknowledged' AND $2='resolved'))
      RETURNING id,anomaly_id,application_id,status,severity,message,created_at,acknowledged_at,resolved_at`, id, status).Scan(&v.ID, &v.AnomalyID, &v.ApplicationID, &v.Status, &v.Severity, &v.Message, &v.CreatedAt, &v.AcknowledgedAt, &v.ResolvedAt)
	if err != nil {
		return nil, err
	}
	return &v, nil
}
func (r *AlertRepository) Exists(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM alerts WHERE id=$1)", id).Scan(&exists)
	return exists, err
}
