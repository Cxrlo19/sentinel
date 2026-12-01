
import pandas as pd

from sklearn.ensemble import IsolationForest
from preprocessing import prepare_features
from sklearn.metrics import (
    accuracy_score,
    classification_report,
    confusion_matrix,
    ConfusionMatrixDisplay
)
import matplotlib.pyplot as plt


training_df = pd.read_csv("../simulator/data/training.csv")
evaluation_df = pd.read_csv("../simulator/data/evaluation.csv")

X_train = prepare_features(training_df)
X_test = prepare_features(evaluation_df)

y_test = evaluation_df["is_anomaly"]



model = IsolationForest(
    n_estimators=200,
    max_samples=1024,
    max_features=1.0,
    contamination=0.05,
    random_state=42,
    n_jobs=-1
)

model.fit(X_train)

print("Model successfully trained")

y_pred = model.predict(X_test)

print(y_pred[:20])
y_pred = (y_pred == -1).astype(int)

print("Accuracy", accuracy_score(y_test, y_pred))

print("\nClassification Report:")
print(classification_report(y_test, y_pred, target_names=["Normal", "Anomaly"]))

cm = confusion_matrix(y_test, y_pred)

ConfusionMatrixDisplay(cm, display_labels=["Normal", "Anomaly"]).plot(cmap="Blues")

evaluation_df["predicted"] = y_pred

scenarios_results = evaluation_df.groupby("scenario").agg(
    total=("is_anomaly", "count"),
    flagged=("predicted", "sum")
)

scenarios_results["detection_rate"] = scenarios_results["flagged"] / scenarios_results["total"]

print("\nScenario Results:")
print(scenarios_results)

plt.show()
