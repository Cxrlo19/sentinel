package services

import (
	"context"
	"errors"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/Cxrlo18/sentinel/backend/internal/repository"
	"github.com/jackc/pgx/v5"
)

type AlertService struct {
	alertRepo   *repository.AlertRepository
	anomalyRepo *repository.AnomalyRepository
}

func NewAlertService(
	alertRepo *repository.AlertRepository,
	anomalyRepo *repository.AnomalyRepository,
) *AlertService {
	return &AlertService{
		alertRepo:   alertRepo,
		anomalyRepo: anomalyRepo,
	}
}

func (s *AlertService) Evaluate(
	ctx context.Context,
	applicationID string,
	anomaly *models.Anomaly,
) (*models.Alert, error) {

	// Check for consecutive anomalies
	consecutive, err := s.anomalyRepo.HasConsecutiveAnomalies(
		ctx,
		applicationID,
		anomaly.ModelID,
		*anomaly.TelemetryID,
	)

	if err != nil {
		return nil, err
	}

	if !consecutive {
		return nil, nil
	}

	// Check for an existing active alert
	exists, err := s.alertRepo.HasActiveAlert(
		ctx,
		applicationID,
	)

	if err != nil {
		return nil, err
	}

	if exists {
		return nil, nil
	}

	// Create the alert
	alert, err := s.alertRepo.Create(
		ctx,
		models.CreateAlertRequest{
			AnomalyID:     anomaly.ID,
			ApplicationID: applicationID,
			Severity:      "high",
			Message:       "Three consecutive anomalous readings detected",
		},
	)

	// Handle duplicate insertion conflicts
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return alert, nil
}
