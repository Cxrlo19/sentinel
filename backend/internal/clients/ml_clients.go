package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/Cxrlo18/sentinel/backend/internal/models"
)

type MLClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewMLClient(baseURL string) *MLClient {
	return &MLClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *MLClient) Predict(
	ctx context.Context,
	req models.PredictionRequest,
) (*models.PredictionResponse, error) {

	// Convert request into JSON
	body, err := json.Marshal(req)

	if err != nil {
		return nil, err
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.baseURL+"/internal/predict",
		bytes.NewBuffer(body),
	)

	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")

	// Send request to FastAPI
	resp, err := c.httpClient.Do(httpReq)

	if err != nil {
		return nil, fmt.Errorf("ML service request failed: %w", err)
	}

	defer resp.Body.Close()

	// Verify response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"ML service returned status %d",
			resp.StatusCode,
		)
	}

	// Decode prediction response
	var prediction models.PredictionResponse

	if err := json.NewDecoder(resp.Body).Decode(&prediction); err != nil {
		return nil, err
	}

	return &prediction, nil
}
