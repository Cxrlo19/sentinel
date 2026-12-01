
from pathlib import Path

import numpy as np

from generator import rng
from build_datasets import build_evaluation_dataset


# Use a different random seed from training
rng.bit_generator.state = (
    np.random.default_rng(2026).bit_generator.state
)

test_df = build_evaluation_dataset(
    n_normal=2000,
    n_per_scenario=100
)

output_dir = Path(__file__).parent / "data"

test_df.to_csv(
    output_dir / "test.csv",
    index=False
)

print("Test shape:", test_df.shape)

print("\nLabel distribution:")
print(test_df["is_anomaly"].value_counts())

print("\nScenario distribution:")
print(test_df["scenario"].value_counts())
