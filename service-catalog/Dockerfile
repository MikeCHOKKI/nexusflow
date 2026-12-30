# ─── Catalog Service ─────────────────────────────────────────
FROM python:3.12-slim AS base
WORKDIR /app

COPY service-catalog/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Génère les stubs Python à partir des définitions partagées
COPY protos/*.proto ./protos/
RUN mkdir -p gen && \
    python -m grpc_tools.protoc --python_out=gen --grpc_python_out=gen -I protos protos/*.proto && \
    touch gen/__init__.py

COPY shared/python/ .
COPY service-catalog/ .

# Tests : docker build --target test (étape ignorée par les builds normaux)
FROM base AS test
RUN pip install --no-cache-dir -r requirements-dev.txt
RUN python -m pytest -q

FROM base
EXPOSE 8082 50052
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8082"]
