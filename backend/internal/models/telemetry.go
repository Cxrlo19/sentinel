package models

import "time"

type Telemetry struct {
	ID             int64     `json:"id"`
	ApplicationID  string    `json:"application_id"`
	Timestamp      time.Time `json:"timestamp"`
	ResponseTimeMS float64   `json:"response_time_ms"`
	RequestCount   int       `json:"request_count"`
	ErrorCount     int       `json:"error_count"`
	CPUUsage       float64   `json:"cpu_usage"`
	MemoryUsage    float64   `json:"memory_usage"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateTelemetryRequest struct {
	ApplicationID  string    `json:"application_id"`
	Timestamp      time.Time `json:"timestamp"`
	ResponseTimeMS *float64  `json:"response_time_ms"`
	RequestCount   *int      `json:"request_count"`
	ErrorCount     *int      `json:"error_count"`
	CPUUsage       *float64  `json:"cpu_usage"`
	MemoryUsage    *float64  `json:"memory_usage"`
}
