package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/Cxrlo18/sentinel/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"math"
)

var ErrInvalidLimit = errors.New("limit must be between 1 and 1000")
var ErrInvalidAlertStatus = errors.New("status must be acknowledged or resolved")
var ErrAlertNotFound = errors.New("alert not found")
var ErrAlertTransition = errors.New("invalid alert status transition")
var ErrInvalidModel = errors.New("version and training_sample_count must be positive integers; evaluation_metrics must be an object")
var ErrModelExists = errors.New("model version already registered")

type IncidentService struct{ pool *pgxpool.Pool }

func NewIncidentService(pool *pgxpool.Pool) *IncidentService { return &IncidentService{pool: pool} }

func validateApplication(ctx context.Context, db repository.DBTX, id string) (string, error) {
	var uuid pgtype.UUID
	if err := uuid.Scan(id); err != nil || !uuid.Valid {
		return "", ErrInvalidApplicationID
	}
	app, err := repository.NewApplicationRepository(db).GetByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrApplicationNotFound
	}
	if err != nil {
		return "", err
	}
	return app.ID, nil
}
func (s *IncidentService) Anomalies(ctx context.Context, id string, limit int) ([]models.Anomaly, error) {
	if limit < 1 || limit > 1000 {
		return nil, ErrInvalidLimit
	}
	app, err := validateApplication(ctx, s.pool, id)
	if err != nil {
		return nil, err
	}
	return repository.NewAnomalyRepository(s.pool).List(ctx, app, limit)
}
func (s *IncidentService) Alerts(ctx context.Context, id string, limit int) ([]models.Alert, error) {
	if limit < 1 || limit > 1000 {
		return nil, ErrInvalidLimit
	}
	app, err := validateApplication(ctx, s.pool, id)
	if err != nil {
		return nil, err
	}
	return repository.NewAlertRepository(s.pool).List(ctx, app, limit)
}
func (s *IncidentService) Predictions(ctx context.Context, id string, limit int) ([]models.PredictionRecord, error) {
	if limit < 1 || limit > 1000 {
		return nil, ErrInvalidLimit
	}
	app, err := validateApplication(ctx, s.pool, id)
	if err != nil {
		return nil, err
	}
	return repository.NewPredictionRepository(s.pool).List(ctx, app, limit)
}
func (s *IncidentService) Transition(ctx context.Context, id int64, status string) (*models.Alert, error) {
	if id < 1 {
		return nil, ErrAlertNotFound
	}
	if status != "acknowledged" && status != "resolved" {
		return nil, ErrInvalidAlertStatus
	}
	repo := repository.NewAlertRepository(s.pool)
	alert, err := repo.Transition(ctx, id, status)
	if errors.Is(err, pgx.ErrNoRows) {
		exists, e := repo.Exists(ctx, id)
		if e != nil {
			return nil, e
		}
		if !exists {
			return nil, ErrAlertNotFound
		}
		return nil, ErrAlertTransition
	}
	return alert, err
}
func (s *IncidentService) Models(ctx context.Context, id string) ([]models.RegistryModel, error) {
	app, err := validateApplication(ctx, s.pool, id)
	if err != nil {
		return nil, err
	}
	return repository.NewMLModelRepository(s.pool).List(ctx, app)
}
func (s *IncidentService) RegisterModel(ctx context.Context, id string, req models.RegisterModelRequest) (*models.RegistryModel, error) {
	if req.Version < 1 || req.Version > math.MaxInt32 || req.TrainingSampleCount < 1 || req.TrainingSampleCount > math.MaxInt32 {
		return nil, ErrInvalidModel
	}
	if len(req.EvaluationMetrics) > 0 {
		var metrics map[string]any
		if err := json.Unmarshal(req.EvaluationMetrics, &metrics); err != nil || metrics == nil {
			return nil, ErrInvalidModel
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.Background())
	app, err := validateApplication(ctx, tx, id)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended(($1::uuid)::text,0))", app); err != nil {
		return nil, err
	}
	var exists bool
	if err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM ml_models WHERE application_id=$1 AND version=$2)", app, req.Version).Scan(&exists); err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrModelExists
	}
	if _, err = tx.Exec(ctx, "UPDATE ml_models SET is_active=FALSE WHERE application_id=$1 AND is_active", app); err != nil {
		return nil, err
	}
	path := fmt.Sprintf("%s/v%d.joblib", app, req.Version)
	var v models.RegistryModel
	err = tx.QueryRow(ctx, `INSERT INTO ml_models(application_id,version,artifact_path,training_sample_count,evaluation_metrics,is_active)
      VALUES($1,$2,$3,$4,$5,TRUE) RETURNING id,application_id,version,algorithm,artifact_path,training_sample_count,evaluation_metrics,is_active,trained_at`,
		app, req.Version, path, req.TrainingSampleCount, req.EvaluationMetrics).Scan(&v.ID, &v.ApplicationID, &v.Version, &v.Algorithm, &v.ArtifactPath, &v.TrainingSampleCount, &v.EvaluationMetrics, &v.IsActive, &v.TrainedAt)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &v, nil
}
