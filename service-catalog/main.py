"""
NexusFlow — Catalog Service
Point d'entrée FastAPI.
- Initialise la base de données (asyncpg) et Redis
- Monte les routes REST et le serveur gRPC en arrière-plan
- Endpoint GET /health
"""

from __future__ import annotations

import logging
import time
from contextlib import asynccontextmanager

from fastapi import FastAPI, Request
from fastapi.middleware.cors import CORSMiddleware

from cache import cache
from config import settings
from db import db
from grpc_server import start_grpc_server
from routes import router
from telemetry import request_id, setup_logs

setup_logs("service-catalog", settings.log_level)
logger = logging.getLogger("catalog")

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
    if request.url.path == "/health":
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
        logger.log(
            logging.ERROR if code >= 500 else logging.INFO,
            "request",
            extra={
                "operation": f"{request.method} {route.path if route else 'unknown'}",
                "code": code,
                "duration_ms": int((time.perf_counter() - start) * 1000),
            },
        )


@app.get("/health")
async def health() -> dict:
    """Endpoint de health-check."""
    return {
        "status": "ok",
        "service": "catalog",
        "grpc_port": settings.grpc_port,
    }
