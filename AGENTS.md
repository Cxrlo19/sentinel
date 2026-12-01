
# Sentinel - Development Guidelines

## Project Overview

Sentinel is an intelligent observability platform that uses
machine learning to detect abnormal application behaviour.

The goal is to help engineering teams monitor application
performance, identify anomalies and investigate alerts.

## Technology Stack

- Backend: Go
- Frontend: Next.js, TypeScript
- UI: Tailwind CSS, shadcn/ui
- ML Service: Python, FastAPI, Scikit-learn
- Database: PostgreSQL
- Infrastructure: Docker Compose
- ML Algorithm: Isolation Forest

## Architecture

The project uses a monorepo with independent services.

- backend/: REST API and business logic
- frontend/: Monitoring dashboard
- ml-service/: Model training and inference
- database/: Database schemas and migrations
- simulator/: Synthetic telemetry generation
- docs/: Project documentation and UML diagrams

The Go backend is responsible for database access.
The frontend communicates with the Go backend.
The Go backend communicates with the ML service through HTTP.

Services must remain loosely coupled.

## MVP Requirements

- Single-company environment
- Support multiple monitored applications
- REST API telemetry ingestion
- Configurable collection interval (default: 10 seconds)
- Raw telemetry retention of 30 days
- Per-application anomaly detection models
- Generate alerts after three consecutive anomalies
- Prevent duplicate active alerts for an application
- Support alert acknowledgement and resolution
- Display historical telemetry and anomalies
- Support synthetic and real application telemetry

## Database

Initial tables:

- applications
- telemetry
- anomalies
- alerts
- ml_models

Use version-controlled SQL migrations.
Enforce database constraints and relationships.
Use parameterized queries.

## Machine Learning

- Train an Isolation Forest model per application.
- Maintain consistent preprocessing during training and inference.
- Version trained models.
- Evaluate models using normal and abnormal telemetry.
- Store model artifacts in persistent storage.
- Do not treat synthetic evaluation as proof of production accuracy.

The ML service detects anomalies.
The Go backend determines when to generate alerts.

## UI/UX Guidelines

- Use a professional, developer-focused interface.
- Take inspiration from Linear, Grafana and Vercel.
- Use Geist Sans and Geist Mono.
- Prioritize dark mode initially.
- Maintain consistent spacing and typography.
- Use accessible colors and reusable components.
- Avoid excessive gradients, shadows and animations.
- Include loading, error and empty states.
- Verify interfaces through browser testing.

## Development Principles

- Keep the MVP simple.
- Follow separation of concerns.
- Prefer readable and maintainable code.
- Validate incoming data.
- Handle errors explicitly.
- Never hardcode credentials or secrets.
- Write tests for core functionality.
- Document important architectural decisions.

## Development Workflow

- Work on one feature at a time.
- Explain significant implementation decisions.
- Do not modify unrelated files.
- Do not introduce dependencies without justification.
- Do not proceed to another phase without approval.
- Verify functionality before considering a task complete.

## Out of Scope for MVP

- Redis
- Kafka
- Kubernetes
- Vector databases
- LLM integration
- RAG
- Multi-tenancy
- OpenTelemetry integration
- Public deployment without authentication

These features may be introduced after the MVP is complete.
