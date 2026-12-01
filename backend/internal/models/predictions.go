package models

type PredictionRequest struct {
	ApplicationID  string  `json:"application_id"`
	ModelVersion   int     `json:"model_version"`
	ResponseTimeMS float64 `json:"response_time_ms"`
	RequestCount   int     `json:"request_count"`
	ErrorCount     int     `json:"error_count"`
	CPUUsage       float64 `json:"cpu_usage"`
	MemoryUsage    float64 `json:"memory_usage"`
}

type PredictionResponse struct {
	ApplicationID string  `json:"application_id"`
	ModelVersion  int     `json:"model_version"`
	IsAnomaly     bool    `json:"is_anomaly"`
	AnomalyScore  float64 `json:"anomaly_score"`
}
