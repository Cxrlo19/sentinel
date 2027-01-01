package clients

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
)

func TestPredict(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/internal/predict" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var req models.PredictionRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ModelVersion != 2 {
			t.Errorf("invalid prediction request")
		}
		_ = json.NewEncoder(w).Encode(models.PredictionResponse{ApplicationID: req.ApplicationID, ModelVersion: 2, IsAnomaly: true, AnomalyScore: -0.25})
	}))
	defer server.Close()
	v, e := NewMLClient(server.URL).Predict(context.Background(), models.PredictionRequest{ApplicationID: "app", ModelVersion: 2})
	if e != nil || v == nil || !v.IsAnomaly || v.AnomalyScore != -0.25 {
		t.Fatalf("bad prediction %v %v", v, e)
	}
}
func TestPredictFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(404) }))
	defer server.Close()
	if _, err := NewMLClient(server.URL).Predict(context.Background(), models.PredictionRequest{}); err == nil {
		t.Fatal("expected error on missing model")
	}
}
