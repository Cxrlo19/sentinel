FROM python:3.12-slim
ENV PYTHONUNBUFFERED=1 UV_PROJECT_ENVIRONMENT=/opt/venv PATH="/opt/venv/bin:$PATH"
RUN python -m pip install --no-cache-dir uv==0.13.15
WORKDIR /app/ml-service
COPY ml-service/pyproject.toml ml-service/uv.lock ./
RUN uv sync --locked --no-dev
COPY ml-service/ ./
COPY simulator/ /app/simulator/
RUN mkdir -p /models
ENV MODEL_DIR=/models
EXPOSE 8000
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
