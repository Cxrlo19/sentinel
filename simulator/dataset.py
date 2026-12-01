
import pandas as pd

from generator import generate_normal
from profiles import PAYMENT_SERVICE


def generate_dataset(profile, n_samples: int) -> pd.DataFrame:
    records = [
        generate_normal(profile)
        for _ in range(n_samples)
    ]

    return pd.DataFrame(records)

pd.set_option("display.max_columns", None)
pd.set_option("display.width", 150)


if __name__ == "__main__":
    df = generate_dataset(PAYMENT_SERVICE, 5000)

    print(df.head())
    print("\nDataset shape:")
    print(df.shape)

    print("\nSummary statistics:")
    print(df.describe())

    print("\nMissing values:")
    print(df.isnull().sum())
