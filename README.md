# Sentinel

[![Sentinel CI](https://github.com/Cxrlo19/sentinel/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/Cxrlo19/sentinel/actions/workflows/ci.yml)

**Intelligent Observability & ML-Powered Anomaly Detection Platform**

Sentinel is a local-first observability platform written in Go, Python and TypeScript. It ingests application telemetry into PostgreSQL, detects abnormalities using versioned Isolation Forest models, persists inference outcomes and manages incidents through a live web dashboard.

## Architecture

```mermaid
flowchart LR
    A[Application or simulator] -->|Ingestion token| B[Go REST API]
    B --> C[(PostgreSQL)]
    B --> D[FastAPI inference service]
    D --> E[(Versioned model artifacts)]
    G[Bootstrap trainer] --> E
    G --> B
    B --> F[Prediction and alert engine]
    H[Next.js dashboard] -->|Admin bearer token| B
    F --> C
```

- Go, Chi, pgx: application registration, validated telemetry ingestion and incident lifecycle.
- PostgreSQL: raw telemetry, result history, anomaly snapshots, model metadata and alerts.
- Python, FastAPI, scikit-learn: Isolation Forest training, inference and model caching.
- Next.js, TypeScript and Tailwind CSS: live operational dashboard, anomaly history, alert management and model registry.
- Docker Compose: reproducible services and demo bootstrap; GitHub Actions: tests, builds and end-to-end pipeline.

## Getting started

Docker Compose v2 and Python 3 are required. Create local credentials and start the full demo:

```sh
python scripts/init_env.py
docker compose --profile demo up -d --build
```

Open http://localhost:3000 and enter the SENTINEL_ADMIN_TOKEN from the generated .env. Bootstrap registers an application and model, then the simulator sends readings every ten seconds. The dashboard auto-refreshes.

- Go API: http://localhost:8080
- PostgreSQL: localhost:5432 (loopback only)
- ML service: internal Compose network
- `docker compose logs bootstrap` reports training/registration progress.
- `docker compose --profile demo down` stops services without deleting data.

See [local operation and deployment](docs/deployment.md) for an existing database upgrade, tokens, safety boundaries, and the verification workflow.

## API

All /api/v1 routes require an Authorization bearer token. The ingestion token can only submit telemetry. Admin access is required for other operations.

| Method | Path | Purpose |
|---|---|---|
| GET | /health | API health (no token) |
| POST / GET | /api/v1/applications | Register / list applications |
| GET / PATCH | /api/v1/applications/{id} | Retrieve / update application |
| POST | /api/v1/telemetry | Submit telemetry and run inference |
| GET | /api/v1/applications/{id}/telemetry | Latest raw readings |
| GET | /api/v1/applications/{id}/predictions | Normal, anomalous, skipped and failed inference |
| GET | /api/v1/applications/{id}/anomalies | Anomaly history |
| GET | /api/v1/applications/{id}/alerts | Alert history |
| PATCH | /api/v1/alerts/{id} | Acknowledge or resolve an alert |
| GET / POST | /api/v1/applications/{id}/models | List / register immutable model versions |

The history endpoints accept a limit of 1–1000 (default 100). Alert transitions are idempotent: open → acknowledged → resolved, or open → resolved. Resolved alerts cannot reopen. A new alert may be created for a later three-reading incident.

Example authenticated telemetry payload:

```json
{
  "application_id": "<registered UUID>",
  "timestamp": "<current UTC ISO 8601 timestamp>",
  "response_time_ms": 150.0,
  "request_count": 250,
  "error_count": 2,
  "cpu_usage": 35.0,
  "memory_usage": 60.0
}
```

## Machine learning

Isolation Forest evaluates response time, request volume, calculated error rate, CPU and memory usage. Anomaly scores below zero indicate an outlier. Bootstrap trains on 5,000 normal synthetic samples and evaluates a separate 2,500-row synthetic test set. Previous independently seeded test results:

| Metric | Value |
|---|---:|
| Test accuracy | 95.16% |
| Precision | 82.28% |
| Recall | 96.60% |
| F1 | 88.87% |
| False-positive rate | 5.20% |

These synthetic results do **not** represent validated production performance. Supported simulated incidents are latency spikes, traffic surges, error surges, CPU saturation and memory pressure. The legacy experiment scripts are retained for research; the bootstrap script is the normal demo setup route.

## Testing

```sh
cd backend
go test ./...
go vet ./...
cd ../ml-service
uv sync --locked
uv run --no-sync python -m unittest discover -s tests -v
cd ../frontend
npm ci
npm run build
```

The integration workflow starts a clean PostgreSQL/API/ML/dashboard stack, runs bootstrap and exercises authentication, ingestion, late-arriving telemetry, alerts, model registry, prediction outcomes and the dashboard API proxy. See [deployment testing instructions](docs/deployment.md#verify-a-fresh-stack). It must run against disposable data.

## Scope and next steps

Local MVP implementation includes telemetry ingestion, application-specific models, anomaly persistence, automatic alerts, their acknowledgement and resolution, browser dashboard and 30-day raw telemetry retention. It is deliberately not a production-cloud deployment.

Future enhancements: evaluate real telemetry, compare deep-learning autoencoders against the Isolation Forest baseline, schedule retraining and model promotion, add robust multi-user identity and production-scale infrastructure.

Author: Carl Baptiste
