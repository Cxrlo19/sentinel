package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Cxrlo18/sentinel/backend/internal/clients"
	"github.com/Cxrlo18/sentinel/backend/internal/database"
	"github.com/Cxrlo18/sentinel/backend/internal/handlers"
	"github.com/Cxrlo18/sentinel/backend/internal/repository"
	"github.com/Cxrlo18/sentinel/backend/internal/services"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func main() {

	// Load environment variables
	if err := godotenv.Load("../.env"); err != nil {
		log.Fatal("Failed to load .env file:", err)
	}

	// Retrieve database URL
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not configured")
	}

	// Connect to PostgreSQL
	pool, err := database.Connect(databaseURL)

	if err != nil {
		log.Fatal(err)
	}

	defer pool.Close()

	log.Println("Successfully connected to PostgreSQL")

	// Application dependencies
	applicationRepo := repository.NewApplicationRepository(pool)

	applicationService := services.NewApplicationService(
		applicationRepo,
	)

	applicationHandler := handlers.NewApplicationHandler(
		applicationService,
	)

	// ML dependencies
	mlServiceURL := os.Getenv("ML_SERVICE_URL")

	if mlServiceURL == "" {
		log.Fatal("ML_SERVICE_URL is not configured")
	}

	mlClient := clients.NewMLClient(mlServiceURL)

	modelRepo := repository.NewMLModelRepository(pool)

	// Repositories
	telemetryRepo := repository.NewTelemetryRepository(pool)
	anomalyRepo := repository.NewAnomalyRepository(pool)
	alertRepo := repository.NewAlertRepository(pool)

	// Alert service
	alertService := services.NewAlertService(
		alertRepo,
		anomalyRepo,
	)

	// Telemetry service
	telemetryService := services.NewTelemetryService(
		telemetryRepo,
		applicationRepo,
		modelRepo,
		mlClient,
		anomalyRepo,
		alertService,
	)

	telemetryHandler := handlers.NewTelemetryHandler(
		telemetryService,
	)

	// Initialize router
	r := chi.NewRouter()

	// Health endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	// API routes
	r.Route("/api/v1", func(r chi.Router) {

		// Application routes
		r.Post("/applications", applicationHandler.Create)
		r.Get("/applications", applicationHandler.GetAll)
		r.Get("/applications/{id}", applicationHandler.GetByID)
		r.Patch("/applications/{id}", applicationHandler.Update)

		// Telemetry routes
		r.Post("/telemetry", telemetryHandler.Create)
		r.Get(
			"/applications/{id}/telemetry",
			telemetryHandler.GetByApplicationID,
		)
	})

	// Start HTTP server
	log.Println("Sentinel API running on port 8080")

	log.Fatal(http.ListenAndServe(":8080", r))
}
