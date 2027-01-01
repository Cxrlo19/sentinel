-- Preserve incident history after expiring raw telemetry.
ALTER TABLE anomalies ADD COLUMN application_id UUID REFERENCES applications(id);
ALTER TABLE anomalies ADD COLUMN observed_at TIMESTAMPTZ;
UPDATE anomalies a SET application_id=t.application_id, observed_at=t.timestamp
FROM telemetry t WHERE t.id=a.telemetry_id;
ALTER TABLE anomalies ALTER COLUMN application_id SET NOT NULL;
ALTER TABLE anomalies ALTER COLUMN observed_at SET NOT NULL;
ALTER TABLE anomalies DROP CONSTRAINT fk_anomaly_telemetry;
ALTER TABLE anomalies ALTER COLUMN telemetry_id DROP NOT NULL;
ALTER TABLE anomalies ADD CONSTRAINT fk_anomaly_telemetry
    FOREIGN KEY(telemetry_id) REFERENCES telemetry(id) ON DELETE SET NULL;
CREATE INDEX idx_anomalies_application_observed ON anomalies(application_id, observed_at DESC);
CREATE INDEX idx_telemetry_retention ON telemetry(timestamp);

CREATE TABLE telemetry_predictions (
    telemetry_id BIGINT PRIMARY KEY REFERENCES telemetry(id) ON DELETE CASCADE,
    model_id UUID REFERENCES ml_models(id),
    status TEXT NOT NULL CHECK(status IN ('normal','anomaly','failed','skipped')),
    anomaly_score DOUBLE PRECISION,
    reason TEXT,
    predicted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (
        (status IN ('normal','anomaly') AND model_id IS NOT NULL AND anomaly_score IS NOT NULL)
        OR (status IN ('failed','skipped') AND anomaly_score IS NULL)
    )
);
-- Old normal/failed inferences were never recorded; don't invent their outcomes.
INSERT INTO telemetry_predictions(telemetry_id,model_id,status,anomaly_score,reason,predicted_at)
SELECT t.id,a.model_id,CASE WHEN a.id IS NULL THEN 'skipped' ELSE 'anomaly' END,
       a.anomaly_score,CASE WHEN a.id IS NULL THEN 'Legacy inference outcome was not recorded' END,
       COALESCE(a.detected_at,t.created_at)
FROM telemetry t LEFT JOIN anomalies a ON a.telemetry_id=t.id;
