
import pandas as pd

from itertools import product
from sklearn.ensemble import IsolationForest
from sklearn.metrics import (
    accuracy_score,
    precision_score,
    recall_score,
    f1_score
)

from preprocessing import prepare_features


training_df = pd.read_csv("../simulator/data/training.csv")
evaluation_df = pd.read_csv("../simulator/data/evaluation.csv")

X_train = prepare_features(training_df)
X_test = prepare_features(evaluation_df)
y_test = evaluation_df["is_anomaly"]

param_grid = {
    "n_estimators": [100, 200, 300],
    "max_samples": [128, 256, 512, 1024],
    "max_features": [0.6, 0.8, 1.0]
}

results = []

for n_estimators, max_samples, max_features in product(
    param_grid["n_estimators"],
    param_grid["max_samples"],
    param_grid["max_features"]
):

    model = IsolationForest(
        n_estimators=n_estimators,
        max_samples=max_samples,
        max_features=max_features,
        contamination=0.05,
        random_state=42,
        n_jobs=-1
    )

    model.fit(X_train)

    y_pred = (model.predict(X_test) == -1).astype(int)

    results.append({
        "n_estimators": n_estimators,
        "max_samples": max_samples,
        "max_features": max_features,
        "accuracy": accuracy_score(y_test, y_pred),
        "precision": precision_score(y_test, y_pred),
        "recall": recall_score(y_test, y_pred),
        "f1": f1_score(y_test, y_pred)
    })

results_df = pd.DataFrame(results)

results_df = results_df.sort_values(
    by="f1",
    ascending=False
)

print(results_df.head(10).round(4).to_string(index=False))
