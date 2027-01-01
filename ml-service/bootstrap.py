"""Idempotent demo application registration, model training and activation."""
import json
import os
import sys
from pathlib import Path
from urllib.request import Request, urlopen
from urllib.error import HTTPError
from uuid import UUID
import tempfile

import joblib
from sklearn.ensemble import IsolationForest
from sklearn.metrics import accuracy_score, precision_score, recall_score, f1_score
from preprocessing import prepare_features

sys.path.insert(0, str(Path(__file__).resolve().parent.parent / "simulator"))
from build_datasets import build_training_dataset, build_evaluation_dataset
from generator import rng
import numpy as np

BASE = os.getenv("SENTINEL_API_URL", "http://localhost:8080").rstrip("/") + "/api/v1"
NAME = os.getenv("SENTINEL_DEMO_APP_NAME", "Payment Service")
MODELS = Path(os.environ.get("MODEL_DIR", str(Path(__file__).resolve().parent / "models")))

def request(method, path, token, data=None):
    req = Request(BASE + path, method=method, headers={
        "Authorization": f"Bearer {token}", "Content-Type": "application/json"
    }, data=None if data is None else json.dumps(data).encode())
    with urlopen(req, timeout=20) as response:
        return json.load(response)

def main():
    token = os.environ["SENTINEL_ADMIN_TOKEN"]
    version = int(os.getenv("SENTINEL_MODEL_VERSION", "1"))
    if version < 1:
        raise ValueError("SENTINEL_MODEL_VERSION must be positive")
    apps = request("GET", "/applications", token) or []
    matches = [a for a in apps if a["name"] == NAME]
    if len(matches) > 1:
        raise RuntimeError("Multiple applications share the demo name; choose a unique name.")
    app = matches[0] if matches else request("POST", "/applications", token, {
        "name": NAME, "description": "Synthetic payment-service telemetry for Sentinel's demo."
    })
    app_id = str(UUID(app["id"]))
    registry = request("GET", f"/applications/{app_id}/models", token)
    registered = next((m for m in registry if m["version"] == version), None)
    path = MODELS / app_id / f"v{version}.joblib"
    if registered and not path.is_file():
        raise RuntimeError(f"Registered model artifact is missing: {path}. Restore it or register a new version.")
    if not registered:
        rng.bit_generator.state = np.random.default_rng(42).bit_generator.state
        training = build_training_dataset(5000)
        rng.bit_generator.state = np.random.default_rng(2026).bit_generator.state
        test = build_evaluation_dataset(2000, 100)
        path.parent.mkdir(parents=True, exist_ok=True)
        if path.is_file():
            model = joblib.load(path)  # Only artifacts in the trusted local model volume.
        else:
            model = IsolationForest(n_estimators=200, max_samples=1024, max_features=1.0,
                                    contamination=0.05, random_state=42, n_jobs=-1)
            model.fit(prepare_features(training))
            with tempfile.NamedTemporaryFile(dir=path.parent, suffix=".tmp", delete=False) as tmp:
                temp = Path(tmp.name)
            try:
                joblib.dump(model, temp)
                # Never overwrite an existing version, even when bootstrap is retried.
                try:
                    os.link(temp, path)
                except FileExistsError:
                    model = joblib.load(path)
            finally:
                temp.unlink(missing_ok=True)
        labels = test["is_anomaly"]
        pred = (model.predict(prepare_features(test)) == -1).astype(int)
        metrics = {"accuracy": accuracy_score(labels, pred), "precision": precision_score(labels, pred, zero_division=0),
                   "recall": recall_score(labels, pred, zero_division=0), "f1": f1_score(labels, pred, zero_division=0),
                   "synthetic": True, "test_samples": len(test)}
        try:
            request("POST", f"/applications/{app_id}/models", token,
                    {"version": version, "training_sample_count": len(training), "evaluation_metrics": metrics})
        except HTTPError as err:
            if err.code != 409:
                raise
            # Another bootstrap may have registered the same immutable model.
            if not any(m["version"] == version for m in request("GET", f"/applications/{app_id}/models", token)):
                raise
        print(f"Registered model v{version}; synthetic test accuracy {metrics['accuracy']:.2%}")
    else:
        print(f"Model v{version} is already registered")
    MODELS.mkdir(parents=True, exist_ok=True)
    marker = MODELS / "demo_application_id"
    marker.write_text(app_id + "\n")
    print(f"Demo application ready: {app_id}")

if __name__ == "__main__":
    main()
