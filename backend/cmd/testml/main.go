package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Cxrlo18/sentinel/backend/internal/clients"
	"github.com/Cxrlo18/sentinel/backend/internal/models"
)

func main() {
	client := clients.NewMLClient("http://localhost:8000")

	req := models.PredictionRequest{
		ApplicationID:  "66508f09-5e7e-46e8-bc04-74608925b2c8",
		ModelVersion:   1,
		ResponseTimeMS: 142.5,
		RequestCount:   250,
		ErrorCount:     3,
		CPUUsage:       34.2,
		MemoryUsage:    62.1,
	}

	prediction, err := client.Predict(
		context.Background(),
		req,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Application ID:", prediction.ApplicationID)
	fmt.Println("Model version:", prediction.ModelVersion)
	fmt.Println("Is anomaly:", prediction.IsAnomaly)
	fmt.Println("Anomaly score:", prediction.AnomalyScore)
}
