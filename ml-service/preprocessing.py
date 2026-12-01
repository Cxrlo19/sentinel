
import pandas as pd
import numpy as np


FEATURES = [
    "response_time_ms",
    "request_count",
    "error_rate",
    "cpu_usage",
    "memory_usage"
]


def prepare_features(df: pd.DataFrame) -> pd.DataFrame:
    df = df.copy()

    df["error_rate"] = np.divide(
        df["error_count"].to_numpy(dtype=float),
        df["request_count"].to_numpy(dtype=float),
        out=np.zeros(len(df)),
        where=df["request_count"].to_numpy() != 0
    )

    return df[FEATURES]
