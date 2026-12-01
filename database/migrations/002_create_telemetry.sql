
CREATE TABLE telemetry (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    application_id UUID NOT NULL,
    timestamp TIMESTAMPTZ NOT NULL,
    response_time_ms DOUBLE PRECISION NOT NULL,
    request_count INTEGER NOT NULL,
    error_count INTEGER NOT NULL,
    cpu_usage DOUBLE PRECISION NOT NULL,
    memory_usage DOUBLE PRECISION NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_telemetry_application
        FOREIGN KEY (application_id)
        REFERENCES applications(id),

    CONSTRAINT chk_response_time
        CHECK (response_time_ms >= 0),

    CONSTRAINT chk_request_count
        CHECK (request_count >= 0),

    CONSTRAINT chk_error_count
        CHECK (error_count >= 0 AND error_count <= request_count),

    CONSTRAINT chk_cpu_usage
        CHECK (cpu_usage BETWEEN 0 AND 100),

    CONSTRAINT chk_memory_usage
        CHECK (memory_usage BETWEEN 0 AND 100),

    CONSTRAINT uq_application_timestamp
        UNIQUE (application_id, timestamp)
);
