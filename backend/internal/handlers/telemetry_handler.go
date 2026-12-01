package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/Cxrlo18/sentinel/backend/internal/services"
	"github.com/go-chi/chi/v5"
)

type TelemetryHandler struct {
	service *services.TelemetryService
}

func NewTelemetryHandler(
	service *services.TelemetryService,
) *TelemetryHandler {
	return &TelemetryHandler{service: service}
}

func (h *TelemetryHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	var req models.CreateTelemetryRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid JSON request",
		})
		return
	}

	telemetry, err := h.service.Create(r.Context(), req)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidApplicationID),
			errors.Is(err, services.ErrMissingTelemetryFields),
			errors.Is(err, services.ErrInvalidTelemetry):

			w.WriteHeader(http.StatusBadRequest)

		case errors.Is(err, services.ErrApplicationNotFound):
			w.WriteHeader(http.StatusNotFound)

		case errors.Is(err, services.ErrApplicationInactive),
			errors.Is(err, services.ErrDuplicateTelemetry):

			w.WriteHeader(http.StatusConflict)

		default:
			log.Printf("Failed to store telemetry: %v", err)

			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Failed to store telemetry",
			})
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(telemetry)
}

func (h *TelemetryHandler) GetByApplicationID(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	applicationID := chi.URLParam(r, "id")

	limit := 100

	if value := r.URL.Query().Get("limit"); value != "" {
		parsedLimit, err := strconv.Atoi(value)

		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Invalid limit",
			})
			return
		}

		limit = parsedLimit
	}

	records, err := h.service.GetByApplicationID(
		r.Context(),
		applicationID,
		limit,
	)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidApplicationID),
			errors.Is(err, services.ErrInvalidTelemetryLimit):

			w.WriteHeader(http.StatusBadRequest)

		case errors.Is(err, services.ErrApplicationNotFound):
			w.WriteHeader(http.StatusNotFound)

		default:
			log.Printf("Failed to retrieve telemetry: %v", err)

			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Failed to retrieve telemetry",
			})
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(records)
}
