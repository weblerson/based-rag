FROM python:3.11-slim AS builder

WORKDIR /APP

ENV PYTHONUNBUFFERED=1
ENV PIP_NO_CACHE_DIR=1

COPY requirements.txt .
RUN pip install --prefix=$HOME/install -r requirements.txt

FROM python:3.11-slim AS runtime

WORKDIR /app

ENV PYTHONUNBUFFERED=1

# Copy installed Python packages from builder
COPY --from=builder /install /usr/local

CMD ["python", "-m", "mineru-api", "--host", "0.0.0.0", "--port", "8000"]