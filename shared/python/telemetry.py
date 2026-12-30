"""Journaux communs aux services Python, avec les mêmes champs que les services Go et PHP."""

from __future__ import annotations

import json
import logging
import re
import sys
from contextvars import ContextVar
from datetime import datetime, timezone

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
        time = datetime.fromtimestamp(record.created, timezone.utc)
        entry = {
            "time": time.isoformat(timespec="microseconds").replace("+00:00", "Z"),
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
