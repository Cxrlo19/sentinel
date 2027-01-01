package models

import "time"

type PredictionRecord struct {
	TelemetryID  int64     `json:"telemetry_id"`
	Timestamp    time.Time `json:"timestamp"`
	ModelID      *string   `json:"model_id"`
	Status       string    `json:"status"`
	AnomalyScore *float64  `json:"anomaly_score"`
	Reason       *string   `json:"reason"`
	PredictedAt  time.Time `json:"predicted_at"`
}
