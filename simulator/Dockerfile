FROM python:3.12-slim
ENV PYTHONUNBUFFERED=1 UV_PROJECT_ENVIRONMENT=/opt/venv PATH="/opt/venv/bin:$PATH"
RUN python -m pip install --no-cache-dir uv==0.13.15
WORKDIR /app
COPY simulator/pyproject.toml simulator/uv.lock ./
RUN uv sync --locked --no-dev
COPY simulator/ ./
CMD ["python", "live.py"]
