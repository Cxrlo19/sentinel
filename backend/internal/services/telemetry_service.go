package services

import (
	"context"
	"errors"
	"log"
	"math"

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
	repo         *repository.TelemetryRepository
	appRepo      *repository.ApplicationRepository
	modelRepo    *repository.MLModelRepository
	mlClient     *clients.MLClient
	anomalyRepo  *repository.AnomalyRepository
	alertService *AlertService
}

func NewTelemetryService(
	repo *repository.TelemetryRepository,
	appRepo *repository.ApplicationRepository,
	modelRepo *repository.MLModelRepository,
	mlClient *clients.MLClient,
	anomalyRepo *repository.AnomalyRepository,
	alertService *AlertService,
) *TelemetryService {

	return &TelemetryService{
		repo:         repo,
		appRepo:      appRepo,
		modelRepo:    modelRepo,
		mlClient:     mlClient,
		anomalyRepo:  anomalyRepo,
		alertService: alertService,
	}
}

func (s *TelemetryService) Create(
	ctx context.Context,
	req models.CreateTelemetryRequest,
) (*models.Telemetry, error) {

	// Validate application UUID
	var uuid pgtype.UUID

	if err := uuid.Scan(req.ApplicationID); err != nil {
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
	if math.IsNaN(*req.ResponseTimeMS) ||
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

	// Verify application exists
	app, err := s.appRepo.GetByID(ctx, req.ApplicationID)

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
	telemetry, err := s.repo.Create(ctx, req)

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
	s.runInference(ctx, telemetry)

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

func (s *TelemetryService) runInference(
	ctx context.Context,
	telemetry *models.Telemetry,
) {

	// Retrieve the active ML model
	model, err := s.modelRepo.GetActiveByApplicationID(
		ctx,
		telemetry.ApplicationID,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		log.Println("No active model for application:",
			telemetry.ApplicationID)
		return
	}

	if err != nil {
		log.Printf("Failed to retrieve model: %v", err)
		return
	}

	// Prepare the prediction request
	req := models.PredictionRequest{
		ApplicationID:  telemetry.ApplicationID,
		ModelVersion:   model.Version,
		ResponseTimeMS: telemetry.ResponseTimeMS,
		RequestCount:   telemetry.RequestCount,
		ErrorCount:     telemetry.ErrorCount,
		CPUUsage:       telemetry.CPUUsage,
		MemoryUsage:    telemetry.MemoryUsage,
	}

	// Request prediction from FastAPI
	prediction, err := s.mlClient.Predict(ctx, req)

	if err != nil {
		log.Printf("Inference failed: %v", err)
		return
	}

	// Persist detected anomalies

	if prediction.IsAnomaly {
		anomaly, err := s.anomalyRepo.Create(
			ctx,
			models.CreateAnomalyRequest{
				TelemetryID:  telemetry.ID,
				ModelID:      model.ID,
				AnomalyScore: prediction.AnomalyScore,
			},
		)

		if err != nil {
			log.Printf("Failed to store anomaly: %v", err)
			return
		}

		log.Printf(
			"Anomaly persisted | Anomaly ID: %d | Telemetry ID: %d",
			anomaly.ID,
			telemetry.ID,
		)

		// Evaluate whether an alert should be generated
		alert, err := s.alertService.Evaluate(
			ctx,
			telemetry.ApplicationID,
			anomaly,
		)

		if err != nil {
			log.Printf("Alert evaluation failed: %v", err)
			return
		}

		if alert != nil {
			log.Printf(
				"Alert generated | Alert ID: %d | Severity: %s",
				alert.ID,
				alert.Severity,
			)
		}
	}

	// Log prediction
	log.Printf(
		"Telemetry ID: %d | Model: V%d | Anomaly: %t | Score: %.6f",
		telemetry.ID,
		prediction.ModelVersion,
		prediction.IsAnomaly,
		prediction.AnomalyScore,
	)
}
