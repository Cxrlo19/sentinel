
from pathlib import Path

import pandas as pd

from generator import generate_normal
from anomalies import generate_anomaly
from profiles import PAYMENT_SERVICE


SCENARIOS = [
    "latency_spike",
    "traffic_surge",
    "error_surge",
    "cpu_saturation",
    "memory_pressure"
]


def build_training_dataset(n_samples: int) -> pd.DataFrame:
    records = [
        generate_normal(PAYMENT_SERVICE)
        for _ in range(n_samples)
    ]

    return pd.DataFrame(records)


def build_evaluation_dataset(
    n_normal: int,
    n_per_scenario: int
) -> pd.DataFrame:

    records = []

    for _ in range(n_normal):
        record = generate_normal(PAYMENT_SERVICE)
        record["is_anomaly"] = 0
        record["scenario"] = "normal"

        records.append(record)

    for scenario in SCENARIOS:
        for _ in range(n_per_scenario):
            record = generate_anomaly(
                PAYMENT_SERVICE,
                scenario
            )

            record["is_anomaly"] = 1
            record["scenario"] = scenario

            records.append(record)

    df = pd.DataFrame(records)

    return df.sample(
        frac=1,
        random_state=42
    ).reset_index(drop=True)


if __name__ == "__main__":
    training_df = build_training_dataset(5000)

    evaluation_df = build_evaluation_dataset(
        n_normal=1000,
        n_per_scenario=100
    )

    output_dir = Path("data")
    output_dir.mkdir(exist_ok=True)

    training_df.to_csv(
        output_dir / "training.csv",
        index=False
    )

    evaluation_df.to_csv(
        output_dir / "evaluation.csv",
        index=False
    )

    print("Training shape:", training_df.shape)
    print("Evaluation shape:", evaluation_df.shape)

    print("\nLabel distribution:")
    print(evaluation_df["is_anomaly"].value_counts())

    print("\nScenario distribution:")
    print(evaluation_df["scenario"].value_counts())
