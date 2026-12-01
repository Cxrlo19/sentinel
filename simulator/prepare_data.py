
import pandas as pd

from preprocessing import prepare_features


training_df = pd.read_csv("data/training.csv")
evaluation_df = pd.read_csv("data/evaluation.csv")

X_train = prepare_features(training_df)

X_test = prepare_features(evaluation_df)
y_test = evaluation_df["is_anomaly"]

print(X_train.head())

print("\nTraining shape:", X_train.shape)
print("Testing shape:", X_test.shape)
print("Target shape:", y_test.shape)

print("\nMissing values:")
print(X_train.isnull().sum())
