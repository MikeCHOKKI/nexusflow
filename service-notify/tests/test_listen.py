"""L'écoute de Redis doit survivre aux coupures et aux messages invalides."""

import asyncio
import json

import pytest
from redis.exceptions import ConnectionError as RedisConnectionError

import main


class FakeRedis:
    """Coupe la connexion entre deux séries de messages, puis arrête le test."""

    def __init__(self, *series):
        self.series = list(series)

    def pubsub(self):
        return self

    async def __aenter__(self):
        return self

    async def __aexit__(self, *_):
        return None

    async def subscribe(self, _channel):
        if not self.series:
            raise asyncio.CancelledError

    async def listen(self):
        yield {"type": "subscribe", "data": 1}
        for data in self.series.pop(0):
            yield {"type": "message", "data": data}
        raise RedisConnectionError("Connection closed by server.")


async def test_reprise_apres_une_coupure(monkeypatch):
    received = []

    async def fake_dispatch(event_type, data):
        received.append(data["order_id"])
        if data["order_id"] == "erreur":
            raise RuntimeError("e-mail impossible")

    monkeypatch.setattr(main, "dispatch", fake_dispatch)
    monkeypatch.setattr(main, "RETRY_SECONDS", 0)

    def event(order_id):
        return json.dumps({"type": "order.created", "data": {"order_id": order_id}})

    redis = FakeRedis([event("avant")], [], ["pas du JSON", "[]", event("erreur"), event("après")])
    with pytest.raises(asyncio.CancelledError):
        await main.listen_forever(redis)

    assert received == ["avant", "erreur", "après"]
