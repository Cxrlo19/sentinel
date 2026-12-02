
import numpy as np

from profiles import ApplicationProfile, PAYMENT_SERVICE


rng = np.random.default_rng(seed=42)



def generate_normal(profile: ApplicationProfile) -> dict:
    response_time = max(
        0,
        rng.normal(
            profile.response_time_mean,
            profile.response_time_std
        )
    )

    request_count = max(
        0,
        int(rng.normal(
            profile.request_count_mean,
            profile.request_count_std
        ))
    )

    error_count = rng.binomial(
        request_count,
        profile.error_rate
    )

    cpu_usage = np.clip(
        rng.normal(profile.cpu_mean, profile.cpu_std),
        0,
        100
    )

    memory_usage = np.clip(
        rng.normal(profile.memory_mean, profile.memory_std),
        0,
        100
    )

    return {
        "response_time_ms": round(float(response_time), 2),
        "request_count": request_count,
        "error_count": int(error_count),
        "cpu_usage": round(float(cpu_usage), 2),
        "memory_usage": round(float(memory_usage), 2)
    }


if __name__ == "__main__":
    for _ in range(5):
        print(generate_normal(PAYMENT_SERVICE))
