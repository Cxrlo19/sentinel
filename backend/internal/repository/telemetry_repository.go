package repository

import (
	"context"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TelemetryRepository struct {
	db *pgxpool.Pool
}

func NewTelemetryRepository(db *pgxpool.Pool) *TelemetryRepository {
	return &TelemetryRepository{db: db}
}

func (r *TelemetryRepository) Create(
	ctx context.Context,
	req models.CreateTelemetryRequest,
) (*models.Telemetry, error) {

	query := `
		INSERT INTO telemetry (
			application_id,
			timestamp,
			response_time_ms,
			request_count,
			error_count,
			cpu_usage,
			memory_usage
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, application_id, timestamp,
		          response_time_ms, request_count,
		          error_count, cpu_usage, memory_usage,
		          created_at
	`

	var telemetry models.Telemetry

	err := r.db.QueryRow(
		ctx,
		query,
		req.ApplicationID,
		req.Timestamp,
		req.ResponseTimeMS,
		req.RequestCount,
		req.ErrorCount,
		req.CPUUsage,
		req.MemoryUsage,
	).Scan(
		&telemetry.ID,
		&telemetry.ApplicationID,
		&telemetry.Timestamp,
		&telemetry.ResponseTimeMS,
		&telemetry.RequestCount,
		&telemetry.ErrorCount,
		&telemetry.CPUUsage,
		&telemetry.MemoryUsage,
		&telemetry.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &telemetry, nil
}

func (r *TelemetryRepository) GetByApplicationID(
	ctx context.Context,
	applicationID string,
	limit int,
) ([]models.Telemetry, error) {

	query := `
		SELECT id, application_id, timestamp,
		       response_time_ms, request_count,
		       error_count, cpu_usage, memory_usage,
		       created_at
		FROM telemetry
		WHERE application_id = $1
		ORDER BY timestamp DESC
		LIMIT $2
	`

	rows, err := r.db.Query(
		ctx,
		query,
		applicationID,
		limit,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	records := make([]models.Telemetry, 0)

	for rows.Next() {
		var telemetry models.Telemetry

		err := rows.Scan(
			&telemetry.ID,
			&telemetry.ApplicationID,
			&telemetry.Timestamp,
			&telemetry.ResponseTimeMS,
			&telemetry.RequestCount,
			&telemetry.ErrorCount,
			&telemetry.CPUUsage,
			&telemetry.MemoryUsage,
			&telemetry.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		records = append(records, telemetry)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return records, nil
}
