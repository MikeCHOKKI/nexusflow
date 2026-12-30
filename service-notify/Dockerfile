# ─── Notification Service ────────────────────────────────────
FROM python:3.12-slim AS base
WORKDIR /app

COPY service-notify/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY shared/python/ .
COPY service-notify/ .

# Tests : docker build --target test (étape ignorée par les builds normaux)
FROM base AS test
RUN pip install --no-cache-dir -r requirements-dev.txt
RUN python -m pytest -q

FROM base
# Python ignore SIGTERM quand il est le premier processus du conteneur
STOPSIGNAL SIGINT
CMD ["python", "main.py"]
