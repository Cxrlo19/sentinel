
import pandas as pd

from fastapi import FastAPI, HTTPException

from app.schemas import PredictionRequest, PredictionResponse
from app.model_manager import ModelManager
from preprocessing import prepare_features


app = FastAPI(
    title="Sentinel ML Service",
    description="Application anomaly detection service",
    version="0.1.0"
)

manager = ModelManager()


@app.get("/health")
def health():
    return {
        "status": "healthy",
        "service": "ml-service"
    }


@app.post(
    "/internal/predict",
    response_model=PredictionResponse
)
def predict(request: PredictionRequest):

    model_version = request.model_version

    try:
        model = manager.get_model(
            request.application_id,
            model_version
        )

    except FileNotFoundError:
        raise HTTPException(
            status_code=404,
            detail="No trained model found for this application"
        )

    telemetry = pd.DataFrame([request.model_dump()])

    X = prepare_features(telemetry)

    prediction = model.predict(X)[0]
    score = model.decision_function(X)[0]

    return PredictionResponse(
        application_id=request.application_id,
        model_version=model_version,
        is_anomaly=bool(prediction == -1),
        anomaly_score=float(score)
    )
