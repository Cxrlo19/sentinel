
import pandas as pd
import matplotlib.pyplot as plt
import joblib
from pathlib import Path

from sklearn.ensemble import IsolationForest
from sklearn.metrics import (
    accuracy_score,
    classification_report,
    confusion_matrix,
    ConfusionMatrixDisplay
)

from preprocessing import prepare_features


def main():
    # Load training and unseen test data
    training_df = pd.read_csv("../simulator/data/training.csv")
    test_df = pd.read_csv("../simulator/data/test.csv")

    # Feature engineering
    X_train = prepare_features(training_df)
    X_test = prepare_features(test_df)
    y_test = test_df["is_anomaly"]

    # Selected model configuration
    model = IsolationForest(
        n_estimators=200,
        max_samples=1024,
        max_features=1.0,
        contamination=0.05,
        random_state=42,
        n_jobs=-1
    )

    # Train
    model.fit(X_train)

    # Predict
    y_pred = (model.predict(X_test) == -1).astype(int)

    # Evaluate
    print("Test Accuracy:", accuracy_score(y_test, y_pred))

    print("\nClassification Report:")
    print(classification_report(
        y_test,
        y_pred,
        target_names=["Normal", "Anomaly"]
    ))

    # Scenario-specific evaluation
    test_df["prediction"] = y_pred

    scenario_results = test_df.groupby("scenario").agg(
        total=("is_anomaly", "count"),
        flagged=("prediction", "sum")
    )

    scenario_results["detection_rate"] = (
        scenario_results["flagged"] /
        scenario_results["total"]
    )

    print("\nScenario Results:")
    print(scenario_results)

    # Confusion matrix
    cm = confusion_matrix(y_test, y_pred)

    ConfusionMatrixDisplay(
        confusion_matrix=cm,
        display_labels=["Normal", "Anomaly"]
    ).plot(cmap="Blues")

    plt.title("Sentinel - Independent Test Results")

    application_id = "66508f09-5e7e-46e8-bc04-74608925b2c8"

    model_dir = Path("models") / application_id
    model_dir.mkdir(parents=True, exist_ok=True)

    model_path = model_dir / "v1.joblib"

    joblib.dump(model, model_path)

    print(f"\nModel saved to {model_path}")

    plt.show()


if __name__ == "__main__":
    main()
