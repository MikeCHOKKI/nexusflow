"""
NexusFlow — Catalog Service
Point d'entrée FastAPI.
- Initialise la base de données (asyncpg) et Redis
- Monte les routes REST et le serveur gRPC en arrière-plan
- Endpoints GET /health et GET /metrics
"""

from __future__ import annotations

import logging
import time
from contextlib import asynccontextmanager

from fastapi import FastAPI, Request, Response
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import JSONResponse
from prometheus_client import CONTENT_TYPE_LATEST, generate_latest

from cache import cache
from config import settings
from db import db
from grpc_server import start_grpc_server
from routes import router
from telemetry import Dependency, check_health, record, request_id, setup_logs

setup_logs("service-catalog", settings.log_level)
logger = logging.getLogger("catalog")

DEPENDENCIES = [
    Dependency("postgres", db.ping),
    Dependency("redis", cache.ping, optional=True),
]

# Référence globale au serveur gRPC pour l'arrêt
_grpc_server = None


@asynccontextmanager
async def lifespan(app: FastAPI):
    """Gère le cycle de vie du service : startup / shutdown."""
    global _grpc_server

    # ── Startup ─────────────────────────────────────────────
    await db.connect()
    await cache.connect()

    _grpc_server = await start_grpc_server()

    yield

    # ── Shutdown ────────────────────────────────────────────
    if _grpc_server:
        await _grpc_server.stop(grace=5)
    await cache.close()
    await db.close()


# ── Application FastAPI ────────────────────────────────────────
app = FastAPI(
    title="NexusFlow Catalog Service",
    description="Microservice de gestion des produits du catalogue",
    version="1.0.0",
    lifespan=lifespan,
    docs_url="/docs",
    redoc_url="/redoc",
)

# CORS — ouvert en interne derrière l'API Gateway
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Montage des routes REST
app.include_router(router, prefix="/api/v1")


@app.middleware("http")
async def observe(request: Request, call_next):
    """Reprend l'identifiant de la requête et note son résultat."""
    if request.url.path in ("/health", "/metrics"):
        return await call_next(request)
    request_id.set(request.headers.get("x-request-id", ""))
    start = time.perf_counter()
    code = 500
    try:
        response = await call_next(request)
        code = response.status_code
        return response
    finally:
        route = request.scope.get("route")
        operation = f"{request.method} {route.path if route else 'unknown'}"
        record(start, operation, str(code), failed=code >= 500)


@app.get("/health")
async def health() -> JSONResponse:
    """État réel du service : interroge PostgreSQL et Redis."""
    state = await check_health("service-catalog", DEPENDENCIES)
    return JSONResponse(state, status_code=503 if state["status"] == "down" else 200)


@app.get("/metrics")
async def metrics() -> Response:
    await check_health("service-catalog", DEPENDENCIES)  # met à jour nexusflow_dependency_up
    return Response(generate_latest(), media_type=CONTENT_TYPE_LATEST)
