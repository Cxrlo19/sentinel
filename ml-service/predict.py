
import joblib
import pandas as pd

from preprocessing import prepare_features


model = joblib.load(
    "models/66508f09-5e7e-46e8-bc04-74608925b2c8/v1.joblib"
)

telemetry = pd.DataFrame([{
    "response_time_ms": 2800,
    "request_count": 260,
    "error_count": 95,
    "cpu_usage": 92.0,
    "memory_usage": 95.0
}])

X = prepare_features(telemetry)

prediction = model.predict(X)[0]
score = model.decision_function(X)[0]

print("Prediction:", "Anomaly" if prediction == -1 else "Normal")
print("Anomaly score:", score)
