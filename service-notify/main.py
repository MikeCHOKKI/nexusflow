#!/usr/bin/env python3
"""Notification Service — NexusFlow.

Point d'entrée asynchrone :
- S'abonne au canal Redis "nexusflow:notifications"
- Boucle d'écoute et dispatch vers les handlers
- Serveur HTTP minimal pour healthcheck (GET /health)
"""

import asyncio
import json
import logging
import time
from http.server import HTTPServer, BaseHTTPRequestHandler
from threading import Thread

import redis.asyncio as aioredis
from redis.exceptions import RedisError

from config import settings
from handlers import dispatch
from telemetry import request_id, setup_logs

logger = logging.getLogger(__name__)

RETRY_SECONDS = 2


class HealthHandler(BaseHTTPRequestHandler):
    """Handler HTTP minimal — répond 200 OK sur /health."""

    def do_GET(self) -> None:
        if self.path == "/health":
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.end_headers()
            self.wfile.write(b'{"status":"ok","service":"notification"}')
        else:
            self.send_response(404)
            self.end_headers()

    def log_message(self, format, *args) -> None:  # noqa: A002
        logger.debug("HTTP %s", format % args)


def run_health_server() -> None:
    """Lance le serveur healthcheck dans un thread dédié."""
    server = HTTPServer(
        (settings.health_host, settings.health_port),
        HealthHandler,
    )
    logger.info(
        "Healthcheck HTTP démarré",
        extra={"host": settings.health_host, "port": settings.health_port},
    )
    server.serve_forever()


async def listen(client) -> None:
    """Écoute le canal et traite les événements, jusqu'à la perte de la connexion."""
    async with client.pubsub() as pubsub:
        await pubsub.subscribe(settings.redis_notifications_channel)
        logger.info(
            "Abonné au canal",
            extra={"channel": settings.redis_notifications_channel},
        )
        async for message in pubsub.listen():
            if message["type"] == "message":
                await handle(message["data"])


async def handle(raw: str) -> None:
    """Traite un message. Un message invalide ou en erreur n'arrête pas l'écoute."""
    try:
        payload = json.loads(raw)
        event_type, data = payload["type"], payload["data"]
    except (ValueError, KeyError, TypeError) as exc:
        logger.warning("Message invalide, ignoré", extra={"error": str(exc), "size": len(raw)})
        return

    request_id.set(payload.get("request_id") or "")
    start = time.perf_counter()
    failure = {}
    try:
        await dispatch(event_type, data)
    except Exception as exc:
        failure = {"error": f"{type(exc).__name__}: {exc}"}
    logger.log(
        logging.ERROR if failure else logging.INFO,
        "request",
        extra={
            "operation": event_type,
            "code": "Error" if failure else "OK",
            "duration_ms": int((time.perf_counter() - start) * 1000),
            "order_id": data.get("order_id"),
            **failure,
        },
    )
    request_id.set("")


async def listen_forever(client) -> None:
    """Se réabonne après chaque coupure de Redis, au lieu d'arrêter le service.

    Redis ne garde pas les messages publiés pendant la coupure : ces e-mails-là
    sont perdus (voir ADR 004).
    """
    while True:
        try:
            await listen(client)
        except (RedisError, OSError) as exc:
            logger.warning("Redis indisponible, nouvel essai", extra={"error": str(exc)})
        await asyncio.sleep(RETRY_SECONDS)


async def main() -> None:
    setup_logs("service-notify", settings.log_level)
    logger.info(
        "Démarrage Notification Service",
        extra={"channel": settings.redis_notifications_channel},
    )

    health_thread = Thread(target=run_health_server, daemon=True)
    health_thread.start()

    client = aioredis.from_url(
        settings.redis_url, decode_responses=True, socket_connect_timeout=2
    )
    async with client:
        await listen_forever(client)


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        logger.info("Arrêt demandé par l'utilisateur")
    except Exception as exc:
        logger.error(
            "Arrêt inattendu",
            extra={"error": str(exc)},
        )
        raise
