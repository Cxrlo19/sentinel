"""Generate a local environment without overwriting existing credentials."""
import secrets
from pathlib import Path
root = Path(__file__).resolve().parents[1]
target = root / ".env"
if target.exists():
    raise SystemExit(".env already exists. No changes made. See README to upgrade it.")
password = secrets.token_hex(24)
content = (root / ".env.example").read_text().replace(
    "REPLACE_WITH_RANDOM_HEX", password
).replace("REPLACE_WITH_ADMIN_TOKEN", secrets.token_hex(32)).replace(
    "REPLACE_WITH_INGEST_TOKEN", secrets.token_hex(32)
)
with target.open("x") as file:
    file.write(content)
target.chmod(0o600)
print("Created .env. Keep it private; use SENTINEL_ADMIN_TOKEN to sign into the dashboard.")
