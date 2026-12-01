
from dataclasses import dataclass


@dataclass
class ApplicationProfile:
    name: str
    response_time_mean: float
    response_time_std: float
    request_count_mean: int
    request_count_std: float
    error_rate: float
    cpu_mean: float
    cpu_std: float
    memory_mean: float
    memory_std: float


PAYMENT_SERVICE = ApplicationProfile(
    name="Payment Service",
    response_time_mean=150,
    response_time_std=25,
    request_count_mean=250,
    request_count_std=30,
    error_rate=0.01,
    cpu_mean=35,
    cpu_std=5,
    memory_mean=60,
    memory_std=4,
)

