"""Outils communs aux tests lancés de l'extérieur sur une pile démarrée."""

import json
import os
import time
import unittest
import urllib.error
import urllib.request
import uuid

API = os.environ.get("API", "http://localhost:8080") + "/api/v1"
COMPLETED, REFUNDED = 3, 5
ADMIN = ("admin@nexusflow.local", "password123")


def call(method, path, token=None, body=None, headers=None, wait=True):
    """Retourne (code HTTP, données). Patiente si la limite de requêtes est atteinte."""
    headers = {"Content-Type": "application/json", **(headers or {})}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    data = None if body is None else json.dumps(body).encode()
    request = urllib.request.Request(API + path, data, headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=20) as response:
            code, raw = response.status, response.read()
    except urllib.error.HTTPError as error:
        code, raw = error.code, error.read()
    if code == 429 and wait:
        time.sleep(5)
        return call(method, path, token, body, None, wait)
    return code, (json.loads(raw).get("data") if raw else None)


def login(email, password):
    code, data = call("POST", "/auth/login", body={"email": email, "password": password})
    assert code == 200, f"connexion de {email} : {code} {data}"
    return data["token"]


def new_customer(name="Client Test"):
    email = f"test-{uuid.uuid4().hex[:12]}@example.com"
    code, data = call(
        "POST", "/auth/register", body={"email": email, "password": "password123", "name": name}
    )
    assert code == 201, f"inscription : {code} {data}"
    return {"token": data["token"], "id": data["user"]["id"], "email": email}


class ShopTest(unittest.TestCase):
    """Un administrateur et deux clients neufs, avec de quoi commander et payer."""

    @classmethod
    def setUpClass(cls):
        cls.admin = login(*ADMIN)
        cls.alice = new_customer("Alice Test")
        cls.bob = new_customer("Bob Test")

    def product(self, price=5000, stock=10):
        code, data = call(
            "POST",
            "/products",
            self.admin,
            {"name": "Produit de test", "description": "x", "price": price, "currency": "XOF",
             "category": "Test", "stock": stock},
        )
        self.assertEqual(code, 201, data)
        return data["id"]

    def stock(self, product_id):
        return call("GET", f"/products/{product_id}", self.admin)[1].get("stock", 0)

    def order(self, customer, product_id, quantity=1):
        """Commande d'un client malhonnête : prix, nom et devise sont toujours falsifiés."""
        item = {"product_id": product_id, "quantity": quantity, "unit_price": 1, "product_name": "Faux nom"}
        return call(
            "POST",
            "/orders",
            customer["token"],
            {"items": [item], "currency": "USD", "shipping_address": "Cotonou"},
        )

    def pay(self, customer, order_id):
        """Paiement d'un client malhonnête : le montant et la devise sont falsifiés."""
        return call(
            "POST",
            "/payments",
            customer["token"],
            {"order_id": order_id, "method": "WAVE", "amount": 1, "currency": "USD"},
        )

    def paid_order(self, customer):
        """Commande payée. Le prestataire simulé refuse un paiement sur dix : on réessaie."""
        _, order = self.order(customer, self.product())
        for _ in range(20):
            code, data = self.pay(customer, order["id"])
            self.assertEqual(code, 200, data)
            if data["payment"]["status"] == COMPLETED:
                return order["id"], data["payment"]["id"]
        self.fail("20 paiements refusés de suite")
