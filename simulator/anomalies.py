
from generator import generate_normal, rng
from profiles import ApplicationProfile, PAYMENT_SERVICE


def generate_anomaly(
    profile: ApplicationProfile,
    scenario: str
) -> dict:

    record = generate_normal(profile)

    match scenario:

        case "latency_spike":
            record["response_time_ms"] *= rng.uniform(3, 10)

        case "traffic_surge":
            record["request_count"] = int(
                record["request_count"] * rng.uniform(3, 6)
            )
            record["cpu_usage"] = rng.uniform(65, 95)
            record["response_time_ms"] *= rng.uniform(1.5, 4)

        case "error_surge":
            record["error_count"] = int(
                rng.binomial(
                    record["request_count"],
                    rng.uniform(0.2, 0.6)
                )
            )

        case "cpu_saturation":
            record["cpu_usage"] = rng.uniform(85, 100)
            record["response_time_ms"] *= rng.uniform(2, 5)

        case "memory_pressure":
            record["memory_usage"] = rng.uniform(85, 99)
            record["response_time_ms"] *= rng.uniform(1.5, 3)

        case _:
            raise ValueError(f"Unknown scenario: {scenario}")

    for field in [
        "response_time_ms",
        "cpu_usage",
        "memory_usage"
    ]:
        record[field] = round(float(record[field]), 2)

    return record


if __name__ == "__main__":
    scenarios = [
        "latency_spike",
        "traffic_surge",
        "error_surge",
        "cpu_saturation",
        "memory_pressure"
    ]

    for scenario in scenarios:
        print(scenario)
        print(generate_anomaly(PAYMENT_SERVICE, scenario))
        print()
