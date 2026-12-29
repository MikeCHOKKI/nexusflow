"""Quels e-mails partent, à qui et avec quel contenu."""

import pytest

import handlers


@pytest.fixture
def sent(monkeypatch):
    """Remplace l'envoi SMTP et retient les e-mails qui seraient partis."""
    emails = []

    async def fake_send_email(to, subject, body):
        emails.append({"to": to, "subject": subject, "body": body})
        return True

    monkeypatch.setattr(handlers, "send_email", fake_send_email)
    return emails


async def test_confirmation_de_commande(sent):
    await handlers.dispatch(
        "order.created",
        {
            "order_id": "c1",
            "customer_email": "alice@example.com",
            "customer_name": "Alice",
            "total_amount": 525000,
            "items": [{"product_name": "Casque Audio BT", "quantity": 2, "unit_price": 75000}],
        },
    )

    assert [e["to"] for e in sent] == ["alice@example.com"]
    assert "c1" in sent[0]["subject"]
    for expected in ("Alice", "Casque Audio BT", "75,000 FCFA", "525,000 FCFA"):
        assert expected in sent[0]["body"]


async def test_expedition(sent):
    await handlers.dispatch(
        "order.status_changed",
        {"order_id": "c1", "customer_email": "alice@example.com", "new_status": "shipped"},
    )
    assert "expédiée" in sent[0]["subject"]


async def test_recu_de_paiement(sent):
    await handlers.dispatch(
        "payment.received",
        {"order_id": "c1", "customer_email": "alice@example.com", "amount": 5000, "transaction_id": "TX-1"},
    )
    assert "5,000 FCFA" in sent[0]["body"]
    assert "TX-1" in sent[0]["body"]


@pytest.mark.parametrize("event", ["order.created", "order.status_changed", "payment.received"])
async def test_aucun_envoi_sans_adresse(sent, event):
    await handlers.dispatch(event, {"order_id": "c1"})
    assert sent == []


async def test_evenement_inconnu_ignore(sent):
    await handlers.dispatch("evenement.inconnu", {"customer_email": "alice@example.com"})
    assert sent == []


@pytest.mark.parametrize(
    "event, field",
    [
        ("order.created", "customer_name"),
        ("order.status_changed", "new_status"),
        ("payment.received", "customer_name"),
        ("payment.failed", "reason"),
    ],
)
async def test_html_du_client_neutralise(sent, event, field):
    await handlers.dispatch(
        event,
        {"order_id": "c1", "customer_email": "a@example.com", "amount": 1, field: "<a href='http://piege'>x</a>"},
    )
    assert "<a href='http://piege'" not in sent[0]["body"]
    assert "&lt;a href" in sent[0]["body"]
