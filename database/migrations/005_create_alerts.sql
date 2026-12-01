
CREATE TABLE alerts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    anomaly_id BIGINT NOT NULL UNIQUE,
    application_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open',
    severity VARCHAR(20) NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    acknowledged_at TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,

    CONSTRAINT fk_alert_anomaly
        FOREIGN KEY (anomaly_id)
        REFERENCES anomalies(id),

    CONSTRAINT fk_alert_application
        FOREIGN KEY (application_id)
        REFERENCES applications(id),

    CONSTRAINT chk_alert_status
        CHECK (status IN ('open', 'acknowledged', 'resolved')),

    CONSTRAINT chk_alert_severity
        CHECK (severity IN ('low', 'medium', 'high', 'critical'))
);

CREATE UNIQUE INDEX uq_active_alert_per_application
ON alerts (application_id)
WHERE status IN ('open', 'acknowledged');
