package models

import "time"

type Alert struct {
	ID             int64      `json:"id"`
	AnomalyID      int64      `json:"anomaly_id"`
	ApplicationID  string     `json:"application_id"`
	Status         string     `json:"status"`
	Severity       string     `json:"severity"`
	Message        string     `json:"message"`
	CreatedAt      time.Time  `json:"created_at"`
	AcknowledgedAt *time.Time `json:"acknowledged_at"`
	ResolvedAt     *time.Time `json:"resolved_at"`
}

type CreateAlertRequest struct {
	AnomalyID     int64  `json:"anomaly_id"`
	ApplicationID string `json:"application_id"`
	Severity      string `json:"severity"`
	Message       string `json:"message"`
}
