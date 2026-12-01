
import pandas as pd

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

contamination_values = [
    0.01,
    0.02,
    0.03,
    0.05,
    0.10
]

results = []

for contamination in contamination_values:

    model = IsolationForest(
        n_estimators=100,
        contamination=contamination,
        random_state=42
    )

    model.fit(X_train)

    y_pred = model.predict(X_test)
    y_pred = (y_pred == -1).astype(int)

    results.append({
        "contamination": contamination,
        "accuracy": accuracy_score(y_test, y_pred),
        "precision": precision_score(y_test, y_pred),
        "recall": recall_score(y_test, y_pred),
        "f1": f1_score(y_test, y_pred)
    })

results_df = pd.DataFrame(results)

print(results_df.round(4).to_string(index=False))
