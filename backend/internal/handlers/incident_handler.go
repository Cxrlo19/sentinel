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

type IncidentHandler struct{ service *services.IncidentService }

func NewIncidentHandler(s *services.IncidentService) *IncidentHandler {
	return &IncidentHandler{service: s}
}
func incidentWrite(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func incidentError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := "Operation failed"
	switch {
	case errors.Is(err, services.ErrInvalidApplicationID), errors.Is(err, services.ErrInvalidLimit), errors.Is(err, services.ErrInvalidAlertStatus), errors.Is(err, services.ErrInvalidModel):
		status = http.StatusBadRequest
		msg = err.Error()
	case errors.Is(err, services.ErrApplicationNotFound), errors.Is(err, services.ErrAlertNotFound):
		status = http.StatusNotFound
		msg = err.Error()
	case errors.Is(err, services.ErrAlertTransition), errors.Is(err, services.ErrModelExists):
		status = http.StatusConflict
		msg = err.Error()
	default:
		log.Printf("Incident request: %v", err)
	}
	incidentWrite(w, status, map[string]string{"error": msg})
}
func limitParam(r *http.Request) (int, error) {
	v := r.URL.Query().Get("limit")
	if v == "" {
		return 100, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 1000 {
		return 0, services.ErrInvalidLimit
	}
	return n, nil
}
func (h *IncidentHandler) Anomalies(w http.ResponseWriter, r *http.Request) {
	n, e := limitParam(r)
	if e != nil {
		incidentError(w, e)
		return
	}
	v, e := h.service.Anomalies(r.Context(), chi.URLParam(r, "id"), n)
	if e != nil {
		incidentError(w, e)
		return
	}
	incidentWrite(w, 200, v)
}
func (h *IncidentHandler) Alerts(w http.ResponseWriter, r *http.Request) {
	n, e := limitParam(r)
	if e != nil {
		incidentError(w, e)
		return
	}
	v, e := h.service.Alerts(r.Context(), chi.URLParam(r, "id"), n)
	if e != nil {
		incidentError(w, e)
		return
	}
	incidentWrite(w, 200, v)
}
func (h *IncidentHandler) Predictions(w http.ResponseWriter, r *http.Request) {
	n, e := limitParam(r)
	if e != nil {
		incidentError(w, e)
		return
	}
	v, e := h.service.Predictions(r.Context(), chi.URLParam(r, "id"), n)
	if e != nil {
		incidentError(w, e)
		return
	}
	incidentWrite(w, 200, v)
}
func (h *IncidentHandler) Transition(w http.ResponseWriter, r *http.Request) {
	id, e := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if e != nil || id < 1 {
		incidentWrite(w, 400, map[string]string{"error": "Invalid alert ID"})
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if e = json.NewDecoder(r.Body).Decode(&req); e != nil {
		incidentWrite(w, 400, map[string]string{"error": "Invalid JSON request"})
		return
	}
	v, e := h.service.Transition(r.Context(), id, req.Status)
	if e != nil {
		incidentError(w, e)
		return
	}
	incidentWrite(w, 200, v)
}
func (h *IncidentHandler) Models(w http.ResponseWriter, r *http.Request) {
	v, e := h.service.Models(r.Context(), chi.URLParam(r, "id"))
	if e != nil {
		incidentError(w, e)
		return
	}
	incidentWrite(w, 200, v)
}
func (h *IncidentHandler) RegisterModel(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		incidentWrite(w, 400, map[string]string{"error": "Invalid JSON request"})
		return
	}
	v, e := h.service.RegisterModel(r.Context(), chi.URLParam(r, "id"), req)
	if e != nil {
		incidentError(w, e)
		return
	}
	incidentWrite(w, 201, v)
}
