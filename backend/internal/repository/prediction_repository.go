package repository

import (
	"context"
	"github.com/Cxrlo18/sentinel/backend/internal/models"
)

type PredictionRepository struct{ db DBTX }

func NewPredictionRepository(db DBTX) *PredictionRepository { return &PredictionRepository{db: db} }
func (r *PredictionRepository) Create(ctx context.Context, id int64, model *string, status string, score *float64, reason *string) error {
	_, err := r.db.Exec(ctx, `INSERT INTO telemetry_predictions(telemetry_id,model_id,status,anomaly_score,reason) VALUES ($1,$2,$3,$4,$5)`, id, model, status, score, reason)
	return err
}
func (r *PredictionRepository) List(ctx context.Context, app string, limit int) ([]models.PredictionRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT p.telemetry_id,t.timestamp,p.model_id,p.status,p.anomaly_score,p.reason,p.predicted_at
    FROM telemetry_predictions p JOIN telemetry t ON t.id=p.telemetry_id WHERE t.application_id=$1 ORDER BY t.timestamp DESC,t.id DESC LIMIT $2`, app, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]models.PredictionRecord, 0)
	for rows.Next() {
		var v models.PredictionRecord
		if err = rows.Scan(&v.TelemetryID, &v.Timestamp, &v.ModelID, &v.Status, &v.AnomalyScore, &v.Reason, &v.PredictedAt); err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
