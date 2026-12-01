package services

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/Cxrlo18/sentinel/backend/internal/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrInvalidApplicationName = errors.New(
	"application name must contain between 1 and 100 characters",
)

type ApplicationService struct {
	repo *repository.ApplicationRepository
}

func NewApplicationService(
	repo *repository.ApplicationRepository,
) *ApplicationService {
	return &ApplicationService{repo: repo}
}

func (s *ApplicationService) Create(
	ctx context.Context,
	req models.CreateApplicationRequest,
) (*models.Application, error) {

	req.Name = strings.TrimSpace(req.Name)

	if req.Name == "" || utf8.RuneCountInString(req.Name) > 100 {
		return nil, ErrInvalidApplicationName
	}

	if req.Description != nil {
		description := strings.TrimSpace(*req.Description)
		req.Description = &description
	}

	return s.repo.Create(ctx, req)
}

func (s *ApplicationService) GetAll(
	ctx context.Context,
) ([]models.Application, error) {
	return s.repo.GetAll(ctx)
}

var ErrApplicationNotFound = errors.New("application not found")
var ErrInvalidApplicationID = errors.New("invalid application ID")

func (s *ApplicationService) GetByID(
	ctx context.Context,
	id string,
) (*models.Application, error) {

	var uuid pgtype.UUID

	if err := uuid.Scan(id); err != nil {
		return nil, ErrInvalidApplicationID
	}

	app, err := s.repo.GetByID(ctx, id)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrApplicationNotFound
	}

	return app, err
}

func (s *ApplicationService) Update(
	ctx context.Context,
	id string,
	req models.UpdateApplicationRequest,
) (*models.Application, error) {

	var uuid pgtype.UUID

	if err := uuid.Scan(id); err != nil {
		return nil, ErrInvalidApplicationID
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)

		if name == "" || utf8.RuneCountInString(name) > 100 {
			return nil, ErrInvalidApplicationName
		}

		req.Name = &name
	}

	if req.Description != nil {
		description := strings.TrimSpace(*req.Description)
		req.Description = &description
	}

	app, err := s.repo.Update(ctx, id, req)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrApplicationNotFound
	}

	return app, err
}
