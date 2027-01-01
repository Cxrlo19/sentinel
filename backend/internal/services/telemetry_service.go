package services

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"math"
	"time"

	"github.com/Cxrlo18/sentinel/backend/internal/clients"
	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/Cxrlo18/sentinel/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	ErrMissingTelemetryFields = errors.New("missing required telemetry fields")
	ErrInvalidTelemetry       = errors.New("invalid telemetry values")
	ErrApplicationInactive    = errors.New("application is inactive")
	ErrDuplicateTelemetry     = errors.New("telemetry already exists for this timestamp")
)

type TelemetryService struct {
	pool     *pgxpool.Pool
	repo     *repository.TelemetryRepository
	appRepo  *repository.ApplicationRepository
	mlClient *clients.MLClient
}

func NewTelemetryService(
	pool *pgxpool.Pool,
	repo *repository.TelemetryRepository,
	appRepo *repository.ApplicationRepository,
	mlClient *clients.MLClient,
) *TelemetryService {

	return &TelemetryService{
		pool:     pool,
		repo:     repo,
		appRepo:  appRepo,
		mlClient: mlClient,
	}
}

func (s *TelemetryService) Create(
	ctx context.Context,
	req models.CreateTelemetryRequest,
) (*models.Telemetry, error) {

	// Validate application UUID
	var uuid pgtype.UUID

	if err := uuid.Scan(req.ApplicationID); err != nil || !uuid.Valid {
		return nil, ErrInvalidApplicationID
	}

	// Verify required fields
	if req.Timestamp.IsZero() ||
		req.ResponseTimeMS == nil ||
		req.RequestCount == nil ||
		req.ErrorCount == nil ||
		req.CPUUsage == nil ||
		req.MemoryUsage == nil {

		return nil, ErrMissingTelemetryFields
	}

	// Validate metric values
	if req.Timestamp.Before(time.Now().Add(-30*24*time.Hour)) || req.Timestamp.After(time.Now().Add(5*time.Minute)) ||
		math.IsNaN(*req.ResponseTimeMS) ||
		math.IsInf(*req.ResponseTimeMS, 0) ||
		*req.ResponseTimeMS < 0 ||
		*req.RequestCount < 0 ||
		*req.RequestCount > math.MaxInt32 ||
		*req.ErrorCount < 0 ||
		*req.ErrorCount > *req.RequestCount ||
		math.IsNaN(*req.CPUUsage) ||
		*req.CPUUsage < 0 ||
		*req.CPUUsage > 100 ||
		math.IsNaN(*req.MemoryUsage) ||
		*req.MemoryUsage < 0 ||
		*req.MemoryUsage > 100 {

		return nil, ErrInvalidTelemetry
	}

	// Serialize ingestion and model activation by application, including late arrivals.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended(($1::uuid)::text,0))", req.ApplicationID); err != nil {
		return nil, err
	}
	appRepo := repository.NewApplicationRepository(tx)
	telemetryRepo := repository.NewTelemetryRepository(tx)
	app, err := appRepo.GetByID(ctx, req.ApplicationID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrApplicationNotFound
	}

	if err != nil {
		return nil, err
	}

	// Verify monitoring is enabled
	if !app.IsActive {
		return nil, ErrApplicationInactive
	}

	// Store telemetry
	telemetry, err := telemetryRepo.Create(ctx, req)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "uq_application_timestamp" {

			return nil, ErrDuplicateTelemetry
		}

		return nil, err
	}

	// Perform automatic ML inference
	if err = s.runInference(ctx, telemetry, tx); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return telemetry, nil
}

var ErrInvalidTelemetryLimit = errors.New(
	"limit must be between 1 and 1000",
)

func (s *TelemetryService) GetByApplicationID(
	ctx context.Context,
	applicationID string,
	limit int,
) ([]models.Telemetry, error) {

	var uuid pgtype.UUID

	if err := uuid.Scan(applicationID); err != nil {
		return nil, ErrInvalidApplicationID
	}

	if limit < 1 || limit > 1000 {
		return nil, ErrInvalidTelemetryLimit
	}

	_, err := s.appRepo.GetByID(ctx, applicationID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrApplicationNotFound
	}

	if err != nil {
		return nil, err
	}

	return s.repo.GetByApplicationID(
		ctx,
		applicationID,
		limit,
	)
}

func (s *TelemetryService) runInference(ctx context.Context, telemetry *models.Telemetry, tx pgx.Tx) error {
	modelRepo := repository.NewMLModelRepository(tx)
	predictionRepo := repository.NewPredictionRepository(tx)
	anomalyRepo := repository.NewAnomalyRepository(tx)
	alertService := NewAlertService(repository.NewAlertRepository(tx), anomalyRepo)
	model, err := modelRepo.GetActiveByApplicationID(ctx, telemetry.ApplicationID)
	if errors.Is(err, pgx.ErrNoRows) {
		reason := "No active model"
		return predictionRepo.Create(ctx, telemetry.ID, nil, "skipped", nil, &reason)
	}
	if err != nil {
		return err
	}
	req := models.PredictionRequest{
		ApplicationID: telemetry.ApplicationID, ModelVersion: model.Version,
		ResponseTimeMS: telemetry.ResponseTimeMS, RequestCount: telemetry.RequestCount,
		ErrorCount: telemetry.ErrorCount, CPUUsage: telemetry.CPUUsage, MemoryUsage: telemetry.MemoryUsage,
	}
	prediction, err := s.mlClient.Predict(ctx, req)
	if err != nil || prediction == nil || prediction.ApplicationID != req.ApplicationID || prediction.ModelVersion != req.ModelVersion || math.IsNaN(prediction.AnomalyScore) || math.IsInf(prediction.AnomalyScore, 0) {
		log.Printf("Inference failed for telemetry %d: %v", telemetry.ID, err)
		reason := "ML service failed or returned an invalid response"
		return predictionRepo.Create(ctx, telemetry.ID, &model.ID, "failed", nil, &reason)
	}
	status := "normal"
	if prediction.IsAnomaly {
		status = "anomaly"
	}
	if err = predictionRepo.Create(ctx, telemetry.ID, &model.ID, status, &prediction.AnomalyScore, nil); err != nil {
		return err
	}
	if prediction.IsAnomaly {
		anomaly, err := anomalyRepo.Create(ctx, models.CreateAnomalyRequest{TelemetryID: telemetry.ID, ModelID: model.ID, AnomalyScore: prediction.AnomalyScore})
		if err != nil {
			return err
		}
		if _, err = alertService.Evaluate(ctx, telemetry.ApplicationID, anomaly); err != nil {
			return err
		}
	}
	return nil
}
