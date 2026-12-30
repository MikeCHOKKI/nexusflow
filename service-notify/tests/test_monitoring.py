"""L'état annoncé doit être celui des dépendances, et les mesures doivent suivre."""

import asyncio
import json
import urllib.error
import urllib.request
from threading import Thread

import pytest

import main
from config import settings
from telemetry import Dependency, check_health


async def answers():
    return True


async def refuses():
    raise OSError("connexion refusée")


async def hangs():
    await asyncio.sleep(60)


@pytest.mark.parametrize(
    "required, optional, status",
    [(answers, answers, "up"), (answers, refuses, "degraded"), (refuses, answers, "down"), (hangs, refuses, "down")],
)
async def test_l_etat_depend_de_ce_qui_manque(required, optional, status):
    health = await check_health(
        "service-test", [Dependency("base", required), Dependency("cache", optional, optional=True)]
    )
    assert health["status"] == status
    assert health["dependencies"]["base"] == ("up" if required is answers else "down")


async def test_le_serveur_dit_que_les_e_mails_ne_partent_pas(monkeypatch):
    class Redis:
        ping = staticmethod(answers)

    monkeypatch.setattr(settings, "health_host", "127.0.0.1")
    monkeypatch.setattr(settings, "health_port", 0)
    monkeypatch.setattr(main, "smtp_answers", refuses)
    server = main.monitoring_server(asyncio.get_running_loop(), Redis())
    Thread(target=server.serve_forever, daemon=True).start()

    def get(path):
        try:
            with urllib.request.urlopen(f"http://127.0.0.1:{server.server_port}{path}", timeout=5) as response:
                return response.status, response.read().decode()
        except urllib.error.HTTPError as error:
            return error.code, error.read().decode()

    code, body = await asyncio.to_thread(get, "/health")
    metrics = (await asyncio.to_thread(get, "/metrics"))[1]
    server.shutdown()

    assert code == 503
    assert json.loads(body)["dependencies"] == {"redis": "up", "smtp": "down"}
    assert 'nexusflow_dependency_up{dependency="smtp"} 0.0' in metrics
