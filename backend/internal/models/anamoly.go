package models

import "time"

type Anomaly struct {
	ID            int64     `json:"id"`
	TelemetryID   *int64    `json:"telemetry_id"`
	ModelID       string    `json:"model_id"`
	AnomalyScore  float64   `json:"anomaly_score"`
	ApplicationID string    `json:"application_id"`
	ObservedAt    time.Time `json:"observed_at"`
	DetectedAt    time.Time `json:"detected_at"`
}

type CreateAnomalyRequest struct {
	TelemetryID  int64   `json:"telemetry_id"`
	ModelID      string  `json:"model_id"`
	AnomalyScore float64 `json:"anomaly_score"`
}
