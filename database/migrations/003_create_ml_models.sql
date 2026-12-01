
CREATE TABLE ml_models (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL,
    version INTEGER NOT NULL,
    algorithm VARCHAR(50) NOT NULL DEFAULT 'isolation_forest',
    artifact_path TEXT NOT NULL,
    training_sample_count INTEGER NOT NULL,
    evaluation_metrics JSONB,
    is_active BOOLEAN NOT NULL DEFAULT FALSE,
    trained_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_model_application
        FOREIGN KEY (application_id)
        REFERENCES applications(id),

    CONSTRAINT uq_application_model_version
        UNIQUE (application_id, version),

    CONSTRAINT chk_model_version
        CHECK (version > 0),

    CONSTRAINT chk_training_samples
        CHECK (training_sample_count > 0)
);

CREATE UNIQUE INDEX uq_active_model_per_application
ON ml_models (application_id)
WHERE is_active = TRUE;
