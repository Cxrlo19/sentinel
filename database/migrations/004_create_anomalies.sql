
CREATE TABLE anomalies (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    telemetry_id BIGINT NOT NULL UNIQUE,
    model_id UUID NOT NULL,
    anomaly_score DOUBLE PRECISION NOT NULL,
    detected_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_anomaly_telemetry
        FOREIGN KEY (telemetry_id)
        REFERENCES telemetry(id),

    CONSTRAINT fk_anomaly_model
        FOREIGN KEY (model_id)
        REFERENCES ml_models(id)
);

CREATE INDEX idx_anomalies_detected_at
ON anomalies (detected_at);
