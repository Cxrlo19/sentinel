import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from uuid import uuid4

import joblib
import pandas as pd
from fastapi import HTTPException
from pydantic import ValidationError
from sklearn.ensemble import IsolationForest

from app.model_manager import ModelManager
from app.schemas import PredictionRequest
from preprocessing import FEATURES, prepare_features

class PreprocessingTests(unittest.TestCase):
    def test_feature_order_and_error_rate(self):
        raw = pd.DataFrame({"response_time_ms":[150,0],"request_count":[100,0],
                            "error_count":[5,0],"cpu_usage":[35,0],"memory_usage":[60,0]})
        features = prepare_features(raw)
        self.assertEqual(list(features.columns), FEATURES)
        self.assertEqual(list(features["error_rate"]), [0.05,0.0])
        self.assertNotIn("error_rate", raw.columns)

class SchemaTests(unittest.TestCase):
    def payload(self):
        return dict(application_id=uuid4(),model_version=1,response_time_ms=150,
                    request_count=100,error_count=5,cpu_usage=35,memory_usage=60)
    def test_valid(self):
        self.assertEqual(PredictionRequest(**self.payload()).request_count,100)
    def test_error_exceeds_requests(self):
        with self.assertRaises(ValidationError):
            PredictionRequest(**dict(self.payload(),error_count=101))
    def test_negative_response(self):
        with self.assertRaises(ValidationError):
            PredictionRequest(**dict(self.payload(),response_time_ms=-1))
    def test_bad_version(self):
        with self.assertRaises(ValidationError):
            PredictionRequest(**dict(self.payload(),model_version=0))

class ModelManagerTests(unittest.TestCase):
    def test_version_and_cache(self):
        with tempfile.TemporaryDirectory() as d, patch.dict(os.environ,{"MODEL_DIR":d}):
            application=uuid4()
            path=Path(d)/str(application)
            path.mkdir()
            data=pd.DataFrame([[100,100,.01,30,50],[120,120,.02,35,60],[110,110,.00,33,55]],columns=FEATURES)
            for version in [1,2]:
                joblib.dump(IsolationForest(n_estimators=5,random_state=version).fit(data),path/f"v{version}.joblib")
            manager=ModelManager()
            first=manager.get_model(application,1)
            self.assertIs(first,manager.get_model(application,1))
            self.assertIsNot(first,manager.get_model(application,2))
            with self.assertRaises(FileNotFoundError):
                manager.get_model(application,3)
