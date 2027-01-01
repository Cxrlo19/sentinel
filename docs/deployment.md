# Local operation and deployment

Sentinel is a single-company MVP intended to run locally. It does not require a paid cloud account. The default Compose configuration publishes the dashboard, API and database on loopback only and keeps ML inference within the Compose network.

## Fresh install

1. Install Docker Engine/Desktop and Compose v2 (Python 3 is used to generate the initial environment).
2. Run `python scripts/init_env.py` in the repository root. It refuses to overwrite an existing .env. The two random tokens are different; do not share them or commit .env.
3. Run `docker compose --profile demo up -d --build`.
4. Check `docker compose ps -a` and `docker compose logs bootstrap`. Bootstrap must exit successfully before the live simulator starts. It creates the Payment Service application, trains an Isolation Forest on 5,000 synthetic normal readings, evaluates on an independently seeded 2,500-row test set, persists the immutable model artifact, and registers/activates its metadata.
5. Open http://localhost:3000 and sign in using SENTINEL_ADMIN_TOKEN from your .env. The initial model and new telemetry should appear. The browser holds the token only in memory. Reloading the page requires sign-in again.

To run without generating continuous synthetic traffic, omit `--profile demo`. To stop, use `docker compose --profile demo down`. The named PostgreSQL and model volumes are preserved. Do not add `-v` unless you deliberately want to erase **all** stored data and models.

## Existing local database

Back up the existing PostgreSQL data and model files before changing versions. If it was manually created with migrations 001–005, validate all five tables and the corresponding schema/constraints; then add `SENTINEL_BASELINE_LEGACY=true` to .env for one startup. The migration system refuses to silently baseline a preexisting partial schema. Remove the opt-in once startup succeeds. Existing predictions without anomaly rows are explicitly marked unknown/skipped rather than fabricated. Existing models must be copied into the mounted models volume using the immutable layout `<application UUID>/v<version>.joblib` before bootstrap; it fails rather than silently replacing a registered missing artifact. For an existing .env, preserve your DB credentials, add two distinct random tokens (at least 32 characters, use random hex), and compare required keys with .env.example. Do not overwrite credentials inadvertently. Compose assumes a URL-safe database password; generate a hex password for a new database.

## Security and production scope

- Admin bearer token: application management, telemetry/history queries, model registration, alert actions.
- Ingestion bearer token: POST /api/v1/telemetry only.
- Keep model artifacts trusted: Joblib deserialization loads Python objects. Never upload untrusted model artifacts.
- Never expose PostgreSQL, the ML endpoint, or the Go API directly to the internet. Use a private network and HTTPS reverse proxy for remote dashboard access, rotate tokens securely, configure backups, resource limits, and monitor infrastructure logs. Full external identity, multi-user RBAC, rate limiting, centralized secrets, and production security review are future work.
- The model registry accepts a new immutable version only. Before registering metadata, place its trained artifact at the fixed path in the model volume. The demo bootstrap does this automatically. A missing artifact or unavailable ML service is recorded as failed inference.
- For real telemetry, use the ingestion token from a server-side collector, never embed it in a public browser or application bundle.

## Operations

- `docker compose logs -f backend ml-service simulator` inspects logs.
- Raw telemetry and corresponding prediction records expire after 30 days, checked at backend boot and hourly. Anomaly snapshots and associated alerts remain queryable; their telemetry references become null after expiry. Avoid treating synthetic test scores as real operational guarantees.
- Ingestion serializes per application in a transaction to persist telemetry, inference outcome, anomalies and alert logic consistently. It accepts in-window late arrivals by event time; timestamps older than 30 days or over five minutes in the future are rejected.
- Alert rules examine the latest three timestamp-ordered readings from the same model, prevent duplicate active alerts, and permit manual acknowledgement and resolution.
- The demo model is synthetic, not validated for production monitoring. Scheduled retraining, independent real telemetry evaluation, and a TensorFlow autoencoder comparison are later improvements.

## Verify a fresh stack

Start PostgreSQL, the ML service, backend and frontend without the demo simulator:

```sh
docker compose up -d --build --wait postgres ml-service backend frontend
docker compose run --rm --build bootstrap
python scripts/smoke_test.py
```

The optional browser check (`python -m pip install playwright==1.62.0`, `python -m playwright install chromium`, then `python scripts/browser_smoke.py`) verifies sign-in, application selection, charts and alert acknowledgement after the API smoke test.

The smoke script writes test telemetry and incidents; **use only an empty disposable demo database**. It refuses to run against a demo application already containing telemetry.
