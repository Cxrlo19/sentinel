package models

import (
	"encoding/json"
	"time"
)

type RegisterModelRequest struct {
	Version             int             `json:"version"`
	TrainingSampleCount int             `json:"training_sample_count"`
	EvaluationMetrics   json.RawMessage `json:"evaluation_metrics"`
}
type RegistryModel struct {
	ID                  string          `json:"id"`
	ApplicationID       string          `json:"application_id"`
	Version             int             `json:"version"`
	Algorithm           string          `json:"algorithm"`
	ArtifactPath        string          `json:"artifact_path"`
	TrainingSampleCount int             `json:"training_sample_count"`
	EvaluationMetrics   json.RawMessage `json:"evaluation_metrics"`
	IsActive            bool            `json:"is_active"`
	TrainedAt           time.Time       `json:"trained_at"`
}
