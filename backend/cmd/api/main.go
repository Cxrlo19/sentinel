package main

import (
	"context"
	"github.com/Cxrlo18/sentinel/backend/internal/middleware"
	"log"
	"net/http"
	"os"
	"time"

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
	_ = godotenv.Load("../.env")
	_ = godotenv.Load(".env")
	admin, ingest := os.Getenv("SENTINEL_ADMIN_TOKEN"), os.Getenv("SENTINEL_INGEST_TOKEN")
	if err := middleware.ValidateTokens(admin, ingest); err != nil {
		log.Fatal(err)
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
	migrationDir := os.Getenv("MIGRATIONS_DIR")
	if migrationDir == "" {
		migrationDir = "../database/migrations"
	}
	if err := database.Migrate(context.Background(), pool, migrationDir, os.Getenv("SENTINEL_BASELINE_LEGACY") == "true"); err != nil {
		log.Fatal(err)
	}
	cleanup := func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		n, e := database.ExpireTelemetry(ctx, pool)
		if e != nil {
			log.Printf("Retention failed: %v", e)
		} else {
			log.Printf("Expired %d raw readings", n)
		}
	}
	cleanup()
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			cleanup()
		}
	}()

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

	telemetryRepo := repository.NewTelemetryRepository(pool)

	// Telemetry service
	telemetryService := services.NewTelemetryService(
		pool,
		telemetryRepo,
		applicationRepo,
		mlClient,
	)

	telemetryHandler := handlers.NewTelemetryHandler(
		telemetryService,
	)

	// Initialize router
	r := chi.NewRouter()
	incidentHandler := handlers.NewIncidentHandler(services.NewIncidentService(pool))
	r.Use(middleware.LimitBody)

	// Health endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy"}`))
	})

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.Auth(admin, ingest))
		r.Get("/applications/{id}/anomalies", incidentHandler.Anomalies)
		r.Get("/applications/{id}/alerts", incidentHandler.Alerts)
		r.Get("/applications/{id}/predictions", incidentHandler.Predictions)
		r.Patch("/alerts/{id}", incidentHandler.Transition)
		r.Get("/applications/{id}/models", incidentHandler.Models)
		r.Post("/applications/{id}/models", incidentHandler.RegisterModel)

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

	server := &http.Server{Addr: ":8080", Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}
