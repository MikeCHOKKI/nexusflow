#!/usr/bin/env python3
"""Notification Service — NexusFlow.

Point d'entrée asynchrone :
- S'abonne au canal Redis "nexusflow:notifications"
- Boucle d'écoute et dispatch vers les handlers
- Serveur HTTP interne : GET /health et GET /metrics
"""

import asyncio
import json
import logging
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from threading import Thread

import redis.asyncio as aioredis
from prometheus_client import CONTENT_TYPE_LATEST, generate_latest
from redis.exceptions import RedisError

from config import settings
from handlers import dispatch
from telemetry import Dependency, check_health, record, request_id, setup_logs

logger = logging.getLogger(__name__)

RETRY_SECONDS = 2


async def smtp_answers() -> None:
    """Échoue si le serveur d'e-mails ne s'ouvre pas."""
    _, writer = await asyncio.open_connection(settings.smtp_host, settings.smtp_port)
    writer.close()


def monitoring_server(loop: asyncio.AbstractEventLoop, client) -> ThreadingHTTPServer:
    """Prépare le serveur interne qui répond à /health et /metrics.

    Il tourne dans son propre fil, mais les contrôles s'exécutent dans la boucle
    qui traite les événements : si elle est bloquée, l'état le montre.
    """
    dependencies = [Dependency("redis", client.ping), Dependency("smtp", smtp_answers)]

    def check() -> dict:
        health = check_health("service-notify", dependencies)
        return asyncio.run_coroutine_threadsafe(health, loop).result(timeout=2)

    class Handler(BaseHTTPRequestHandler):
        def do_GET(self) -> None:
            if self.path == "/health":
                state = check()
                self.reply(503 if state["status"] == "down" else 200, "application/json", json.dumps(state).encode())
            elif self.path == "/metrics":
                check()  # met à jour nexusflow_dependency_up
                self.reply(200, CONTENT_TYPE_LATEST, generate_latest())
            else:
                self.reply(404, "text/plain", b"")

        def reply(self, code: int, content_type: str, body: bytes) -> None:
            self.send_response(code)
            self.send_header("Content-Type", content_type)
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, format, *args) -> None:  # noqa: A002
            """Pas de journal : ces appels reviennent toutes les quelques secondes."""

    return ThreadingHTTPServer((settings.health_host, settings.health_port), Handler)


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
    code = "Error" if failure else "OK"
    record(start, event_type, code, failed=bool(failure), order_id=data.get("order_id"), **failure)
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

    client = aioredis.from_url(
        settings.redis_url, decode_responses=True, socket_connect_timeout=2
    )
    async with client:
        server = monitoring_server(asyncio.get_running_loop(), client)
        Thread(target=server.serve_forever, daemon=True).start()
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
