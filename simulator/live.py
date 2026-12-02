
import time
import requests
import random

from datetime import datetime, timezone
from profiles import PAYMENT_SERVICE
from generator import generate_normal
from anomalies import generate_anomaly

API_URL = "http://localhost:8080/api/v1/telemetry"

APPLICATION_ID = "66508f09-5e7e-46e8-bc04-74608925b2c8"

INTERVAL = 10
NORMAL_READINGS = 12
INCIDENT_READINGS = 6
RECOVERY_READINGS = 6

SCENARIOS = [
    "latency_spike",
    "traffic_surge",
    "error_surge",
    "cpu_saturation",
    "memory_pressure"
]


def send_telemetry(telemetry):
    payload = {
        "application_id": APPLICATION_ID,
        "timestamp": datetime.now(timezone.utc).isoformat(),
        **telemetry,
    }

    try:
        response = requests.post(
            API_URL,
            json=payload,
            timeout=10,
        )

        response.raise_for_status()

        print(f"Telemetry submitted | ID: {response.json()['id']}")

    except requests.RequestException as error:
        print(f"Telemetry submission failed: {error}")



def main():
    print("Sentinel Live Telemetry Simulator")
    print(f"Application: {PAYMENT_SERVICE.name}")
    print(f"Interval: {INTERVAL} seconds")

    try:
        while True:

            print("\n--- Normal operation ---")

            for _ in range(NORMAL_READINGS):
                telemetry = generate_normal(PAYMENT_SERVICE)
                send_telemetry(telemetry)
                time.sleep(INTERVAL)

            scenario = random.choice(SCENARIOS)

            print(f"\n--- Incident: {scenario} ---")

            for _ in range(INCIDENT_READINGS):
                telemetry = generate_anomaly(
                    PAYMENT_SERVICE,
                    scenario
                )

                send_telemetry(telemetry)
                time.sleep(INTERVAL)

            print("\n--- Recovery ---")

            for _ in range(RECOVERY_READINGS):
                telemetry = generate_normal(PAYMENT_SERVICE)
                send_telemetry(telemetry)
                time.sleep(INTERVAL)

    except KeyboardInterrupt:
        print("\nSimulator stopped.")



if __name__ == "__main__":
    main()
