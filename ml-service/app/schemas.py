
from uuid import UUID

from pydantic import BaseModel, Field, model_validator


class PredictionRequest(BaseModel):
    application_id: UUID
    model_version: int = Field(default=1, ge=1)

    response_time_ms: float = Field(ge=0)
    request_count: int = Field(ge=0)
    error_count: int = Field(ge=0)
    cpu_usage: float = Field(ge=0, le=100)
    memory_usage: float = Field(ge=0, le=100)

    @model_validator(mode="after")
    def validate_error_count(self):
        if self.error_count > self.request_count:
            raise ValueError(
                "Error count cannot exceed request count"
            )

        return self


class PredictionResponse(BaseModel):
    application_id: UUID
    model_version: int
    is_anomaly: bool
    anomaly_score: float
