package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
	"github.com/Cxrlo18/sentinel/backend/internal/services"
	"github.com/go-chi/chi/v5"
)

type ApplicationHandler struct {
	service *services.ApplicationService
}

func NewApplicationHandler(
	service *services.ApplicationService,
) *ApplicationHandler {
	return &ApplicationHandler{service: service}
}

func (h *ApplicationHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	var req models.CreateApplicationRequest

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid JSON request",
		})
		return
	}

	app, err := h.service.Create(r.Context(), req)

	if err != nil {
		if errors.Is(err, services.ErrInvalidApplicationName) {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{
				"error": err.Error(),
			})
			return
		}

		log.Printf("Failed to create application: %v", err)

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Failed to create application",
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(app)
}

func (h *ApplicationHandler) GetAll(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	applications, err := h.service.GetAll(r.Context())

	if err != nil {
		log.Printf("Failed to retrieve applications: %v", err)

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Failed to retrieve applications",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(applications)
}

func (h *ApplicationHandler) GetByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	id := chi.URLParam(r, "id")

	app, err := h.service.GetByID(r.Context(), id)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidApplicationID):
			w.WriteHeader(http.StatusBadRequest)

		case errors.Is(err, services.ErrApplicationNotFound):
			w.WriteHeader(http.StatusNotFound)

		default:
			log.Printf("Failed to retrieve application: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Failed to retrieve application",
			})
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(app)
}

func (h *ApplicationHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	w.Header().Set("Content-Type", "application/json")

	id := chi.URLParam(r, "id")

	var req models.UpdateApplicationRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid JSON request",
		})
		return
	}

	app, err := h.service.Update(r.Context(), id, req)

	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidApplicationID),
			errors.Is(err, services.ErrInvalidApplicationName):

			w.WriteHeader(http.StatusBadRequest)

		case errors.Is(err, services.ErrApplicationNotFound):
			w.WriteHeader(http.StatusNotFound)

		default:
			log.Printf("Failed to update application: %v", err)

			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Failed to update application",
			})
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(app)
}
