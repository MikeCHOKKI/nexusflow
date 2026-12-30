"""Les journaux doivent être lisibles par un programme, suivis et sans donnée personnelle."""

import json
import logging

import pytest

import main
import notifier
from telemetry import JsonFormatter, request_id


@pytest.fixture
def lines(caplog):
    caplog.set_level(logging.INFO)
    caplog.handler.setFormatter(JsonFormatter("service-notify"))
    return lambda: [json.loads(line) for line in caplog.handler.stream.getvalue().splitlines()]


async def test_l_evenement_garde_l_identifiant_de_la_requete(lines, monkeypatch):
    async def fake_dispatch(_event_type, _data):
        logging.getLogger("notifier").info("E-mail envoyé")

    monkeypatch.setattr(main, "dispatch", fake_dispatch)
    await main.handle(json.dumps({"type": "order.created", "data": {"order_id": "c1"}, "request_id": "abc"}))

    sent, request = lines()
    assert sent["request_id"] == request["request_id"] == "abc"
    assert (request["operation"], request["code"], request["order_id"]) == ("order.created", "OK", "c1")
    assert request["level"] == "INFO" and request["service"] == "service-notify"
    assert request_id.get() == "", "l'événement suivant ne doit pas hériter de l'identifiant"


async def test_un_envoi_rate_ne_revele_pas_l_adresse(lines, monkeypatch):
    async def refuse(*_args, **_kwargs):
        raise OSError('550 "alice@example.com" refusée par smtp://robot:secret@mailhog')

    monkeypatch.setattr(notifier.aiosmtplib, "send", refuse)
    data = {"order_id": "c1", "customer_email": "alice@example.com", "new_status": "shipped"}
    await main.handle(json.dumps({"type": "order.status_changed", "data": data}))

    *_, failure, request = lines()
    assert "alice" not in json.dumps(lines()) and "secret" not in json.dumps(lines())
    assert "refusée" in failure["error"] and failure["subject"] == "Commande #c1 expédiée"
    assert (request["level"], request["code"]) == ("ERROR", "Error"), "un e-mail perdu n'est pas un succès"
