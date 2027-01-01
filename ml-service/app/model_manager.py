
from pathlib import Path
import os
from uuid import UUID

import joblib
from sklearn.ensemble import IsolationForest


class ModelManager:

    def __init__(self):
        self.models_dir = Path(os.environ.get("MODEL_DIR", str(Path(__file__).resolve().parent.parent / "models")))

        self.cache: dict[
            tuple[UUID, int], IsolationForest
        ] = {}

    def get_model(
        self,
        application_id: UUID,
        version: int = 1
    ) -> IsolationForest:

        cache_key = (application_id, version)

        # Return cached model if available
        if cache_key in self.cache:
            return self.cache[cache_key]

        # Locate model artifact
        model_path = (
            self.models_dir
            / str(application_id)
            / f"v{version}.joblib"
        )

        if not model_path.is_file():
            raise FileNotFoundError(
                f"Model not found for application "
                f"{application_id}, version {version}"
            )

        # Load and cache model
        model = joblib.load(model_path)

        self.cache[cache_key] = model

        return model
