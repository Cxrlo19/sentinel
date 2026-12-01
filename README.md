# Sentinel

**Intelligent Observability & ML-Powered Anomaly Detection Platform**

Sentinel is an observability platform designed to monitor application performance, detect abnormal system behavior using machine learning, and generate operational alerts.

The platform combines a Go backend, a Python machine learning service, and PostgreSQL to provide automated telemetry ingestion, model inference, model versioning, and application monitoring.

> Status: Under active development.

## Features

- Application registration and monitoring
- Automated telemetry ingestion and validation
- ML-powered anomaly detection using Isolation Forest
- Cross-language service-to-service communication
- Application-specific machine learning models
- PostgreSQL-backed model registry
- Dynamic model version selection
- In-memory model caching
- Synthetic telemetry generation
- Model training, hyperparameter tuning, and evaluation

## System Architecture

```mermaid
flowchart TD
    A[Applications / Simulator] --> B[Go REST API]
    B --> C[(PostgreSQL)]
    B --> D[Python FastAPI ML Service]
    D --> E[Model Manager]
    E --> F[Isolation Forest]
    F --> G[Prediction]
    G --> B
    B --> H[Anomaly and Alert Engine - Planned]
    I[Next.js Dashboard - Planned] --> B
```

## Technology Stack

| Component | Technology |
|---|---|
| Backend | Go, Chi, pgx |
| ML Service | Python, FastAPI |
| Machine Learning | Scikit-learn, Isolation Forest |
| Data Processing | NumPy, Pandas |
| Database | PostgreSQL |
| Infrastructure | Docker, Docker Compose |
| Python Package Management | uv |
| Model Serialization | Joblib |
| Frontend (Planned) | Next.js, TypeScript, Tailwind CSS, shadcn/ui |

## Machine Learning

Sentinel uses an unsupervised Isolation Forest model to detect abnormal application behavior.

### Input Features

- Response time
- Request count
- Error rate
- CPU utilization
- Memory utilization

### Training Configuration

| Parameter | Value |
|---|---|
| Algorithm | Isolation Forest |
| Training samples | 5,000 |
| Number of estimators | 200 |
| Maximum samples | 1,024 |
| Maximum features | 1.0 |
| Contamination | 0.05 |
| Random state | 42 |

### Model Performance

Evaluated on an independent synthetic test dataset containing 2,500 samples.

| Metric | Result |
|---|---:|
| Accuracy | 95.16% |
| Precision | 82.28% |
| Recall | 96.60% |
| F1 Score | 88.87% |
| False Positive Rate | 5.20% |

These results are based on synthetic telemetry and do not represent validated production performance.

### Supported Anomaly Scenarios

- Latency spikes
- Traffic surges
- Error surges
- CPU saturation
- Memory pressure

## Project Structure

```text
sentinel/
├── backend/
│   ├── cmd/
│   └── internal/
│       ├── clients/
│       ├── database/
│       ├── handlers/
│       ├── models/
│       ├── repository/
│       └── services/
├── ml-service/
│   ├── app/
│   └── models/
├── simulator/
├── database/
│   └── migrations/
├── frontend/
├── docs/
├── docker-compose.yml
├── .env.example
├── .gitignore
└── README.md
```

## API Endpoints

### Backend

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Backend health check |
| POST | `/api/v1/applications` | Register an application |
| GET | `/api/v1/applications` | Retrieve applications |
| GET | `/api/v1/applications/{id}` | Retrieve an application |
| PATCH | `/api/v1/applications/{id}` | Update an application |
| POST | `/api/v1/telemetry` | Ingest and analyze telemetry |
| GET | `/api/v1/applications/{id}/telemetry` | Retrieve historical telemetry |

### ML Service

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | ML service health check |
| POST | `/internal/predict` | Perform model inference |

## Local Development

### Prerequisites

- Go
- Python 3.12
- uv
- Docker and Docker Compose

### Start PostgreSQL

```bash
docker compose up -d
```

Configure environment variables using `.env.example` and apply the database migrations in numerical order.

### Start the ML Service

```bash
cd ml-service
uv sync
uv run uvicorn app.main:app --port 8000
```

### Start the Backend

```bash
cd backend
go mod download
go run ./cmd/api
```

Generate the synthetic datasets, train the model, and register its metadata in PostgreSQL before testing automatic inference.

### Service Addresses

| Service | Address |
|---|---|
| Backend API | http://localhost:8080 |
| ML Service | http://localhost:8000 |
| ML API Documentation | http://localhost:8000/docs |
| PostgreSQL | localhost:5432 |

## Development Roadmap

- [x] Project architecture
- [x] PostgreSQL database design
- [x] Application management API
- [x] Telemetry ingestion API
- [x] Synthetic data generation
- [x] Anomaly scenario generation
- [x] Model training and evaluation
- [x] FastAPI inference service
- [x] Model caching
- [x] Model registry
- [x] Dynamic model version selection
- [x] Automatic ML inference
- [ ] Anomaly persistence
- [ ] Automatic alert generation
- [ ] Live telemetry simulator
- [ ] Observability dashboard
- [ ] Authentication and authorization
- [ ] Automated testing and CI/CD
- [ ] Automated model retraining
- [ ] Production deployment

## Project Objectives

Sentinel explores practical engineering concepts involved in developing and deploying machine learning systems:

- Distributed systems
- ML infrastructure
- MLOps
- Data engineering
- Model lifecycle management
- Backend engineering
- System observability
- Service reliability

The objective is to develop an integrated machine learning system that goes beyond standalone model training and experimentation.