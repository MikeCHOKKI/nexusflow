"""Journaux, mesures et contrôle d'état communs aux services Python.

Les services Go et PHP écrivent les mêmes champs et exposent les mêmes mesures.
"""

from __future__ import annotations

import asyncio
import json
import logging
import re
import sys
import time
from collections.abc import Awaitable, Callable
from contextvars import ContextVar
from dataclasses import dataclass
from datetime import datetime, timezone

from prometheus_client import Gauge, Histogram

# Identifiant de la requête en cours, ajouté à chaque ligne écrite pour elle.
request_id: ContextVar[str] = ContextVar("request_id", default="")

_LEVELS = {"WARNING": "WARN", "CRITICAL": "ERROR"}
_STANDARD = set(vars(logging.makeLogRecord({}))) | {"message", "asctime", "taskName", "color_message"}
# Dernier filet : une bibliothèque peut citer une adresse ou une URL avec mot de
# passe dans son message d'erreur.
_PRIVATE = re.compile(r"[^\s\"'<>(),\\]+@[^\s\"'<>(),\\]+")


class JsonFormatter(logging.Formatter):
    """Une ligne = un objet JSON. Les champs passés dans ``extra`` sont gardés."""

    def __init__(self, service: str) -> None:
        super().__init__()
        self.service = service

    def format(self, record: logging.LogRecord) -> str:
        moment = datetime.fromtimestamp(record.created, timezone.utc)
        entry = {
            "time": moment.isoformat(timespec="microseconds").replace("+00:00", "Z"),
            "level": _LEVELS.get(record.levelname, record.levelname),
            "msg": record.getMessage(),
            "service": self.service,
            **{key: value for key, value in vars(record).items() if key not in _STANDARD},
        }
        if record.exc_info:
            entry["stack"] = self.formatException(record.exc_info)
        if request_id.get():
            entry["request_id"] = request_id.get()
        line = json.dumps(entry, ensure_ascii=False, default=str, separators=(",", ":"))
        return _PRIVATE.sub("[masqué]", line)


def setup_logs(service: str, level: str = "INFO") -> None:
    """Fait passer tous les journaux du processus, bibliothèques comprises, par ce format."""
    handler = logging.StreamHandler(sys.stdout)
    handler.setFormatter(JsonFormatter(service))
    logging.basicConfig(level=level.upper(), handlers=[handler], force=True)
    # Uvicorn installe ses propres sorties. Ses lignes d'accès feraient doublon
    # avec les nôtres, qui portent l'identifiant et la durée.
    for name in ("uvicorn", "uvicorn.error"):
        logging.getLogger(name).handlers.clear()
        logging.getLogger(name).propagate = True
    logging.getLogger("uvicorn.access").disabled = True


# ── Mesures ─────────────────────────────────────────────────────

_REQUESTS = Histogram(
    "nexusflow_request_duration_seconds",
    "Duration of the requests handled by the service.",
    ["operation", "code"],
    buckets=(0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10),
)
_DEPENDENCY_UP = Gauge(
    "nexusflow_dependency_up", "1 if the dependency answers, 0 otherwise.", ["dependency"]
)


def record(start: float, operation: str, code: str, failed: bool, **fields) -> None:
    """Journalise et mesure une demande terminée. ``start`` vient de time.perf_counter()."""
    elapsed = time.perf_counter() - start
    _REQUESTS.labels(operation, code).observe(elapsed)
    logging.getLogger("request").log(
        logging.ERROR if failed else logging.INFO,
        "request",
        extra={"operation": operation, "code": code, "duration_ms": int(elapsed * 1000), **fields},
    )


# ── État du service ─────────────────────────────────────────────

CHECK_TIMEOUT = 1.0  # secondes : une dépendance plus lente n'est utile à personne


@dataclass(frozen=True)
class Dependency:
    name: str
    check: Callable[[], Awaitable[object]]
    optional: bool = False  # le service fait quand même son travail sans elle


async def check_health(service: str, dependencies: list[Dependency]) -> dict:
    """Interroge toutes les dépendances en même temps et en déduit l'état du service."""

    async def answers(dependency: Dependency) -> bool:
        try:
            await asyncio.wait_for(dependency.check(), CHECK_TIMEOUT)
            return True
        except Exception:
            return False

    results = await asyncio.gather(*map(answers, dependencies))
    status = "up"
    for dependency, answered in zip(dependencies, results):
        _DEPENDENCY_UP.labels(dependency.name).set(answered)
        if not answered and not dependency.optional:
            status = "down"
        elif not answered and status == "up":
            status = "degraded"
    return {
        "service": service,
        "status": status,
        "dependencies": {d.name: "up" if ok else "down" for d, ok in zip(dependencies, results)},
    }
