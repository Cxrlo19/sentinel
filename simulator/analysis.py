
import matplotlib.pyplot as plt

from dataset import generate_dataset
from profiles import PAYMENT_SERVICE


df = generate_dataset(PAYMENT_SERVICE, 5000)

df.hist(
    bins=30,
    figsize=(12, 8),
    edgecolor="black"
)

plt.suptitle("Payment Service - Normal Telemetry")
plt.tight_layout()
plt.show()
