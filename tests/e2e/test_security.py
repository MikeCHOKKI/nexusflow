"""Règles de sécurité vérifiées de l'extérieur, sur une pile démarrée.

Lancer avec : make e2e. Chaque test crée ses propres comptes et produits, donc la
suite peut être relancée sans remettre la base à zéro.
"""

import json
import os
import time
import unittest
import urllib.error
import urllib.request
import uuid
from concurrent.futures import ThreadPoolExecutor

API = os.environ.get("API", "http://localhost:8080") + "/api/v1"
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


class SecurityTest(unittest.TestCase):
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

    # ─── Droits ────────────────────────────────────────────────

    def test_un_client_n_a_pas_les_droits_d_administrateur(self):
        product_id = self.product()
        _, order = self.order(self.alice, product_id)
        forbidden = [
            ("GET", "/users", None),
            ("GET", f"/users/{self.alice['id']}", None),
            ("PATCH", f"/users/{self.alice['id']}/toggle-status", None),
            ("POST", "/products", {"name": "x", "price": 1, "category": "x"}),
            ("PUT", f"/products/{product_id}", {"price": 1}),
            ("DELETE", f"/products/{product_id}", None),
            ("PUT", f"/orders/{order['id']}/status", {"status": "delivered"}),
            ("POST", f"/payments/{uuid.uuid4()}/refund", {"reason": "x"}),
            ("GET", "/dashboard/stats", None),
        ]
        for method, path, body in forbidden:
            with self.subTest(f"{method} {path}"):
                self.assertEqual(call(method, path, self.bob["token"], body)[0], 403)

    def test_l_administrateur_garde_ses_droits(self):
        for path in ("/users", "/dashboard/stats", "/payments", "/orders"):
            with self.subTest(path):
                self.assertEqual(call("GET", path, self.admin)[0], 200)

    def test_l_administrateur_modifie_et_supprime_un_produit(self):
        product_id = self.product(price=5000, stock=10)
        code, data = call("PUT", f"/products/{product_id}", self.admin, {"price": 7000})
        self.assertEqual(code, 200, data)
        self.assertEqual((data["price"], data["stock"]), (7000, 10))
        self.assertEqual(call("DELETE", f"/products/{product_id}", self.admin)[0], 204)
        self.assertEqual(call("GET", f"/products/{product_id}", self.admin)[0], 404)

    def test_chacun_ne_voit_que_ses_commandes_et_ses_paiements(self):
        _, order = self.order(self.alice, self.product())
        code, data = self.pay(self.alice, order["id"])
        self.assertEqual(code, 200, data)
        payment_id = data["payment"]["id"]

        self.assertEqual(call("GET", f"/payments/{payment_id}", self.alice["token"])[0], 200)
        self.assertEqual(call("GET", f"/payments/{payment_id}", self.admin)[0], 200)
        self.assertEqual(call("GET", f"/payments/{payment_id}", self.bob["token"])[0], 404)
        self.assertEqual(call("GET", f"/orders/{order['id']}", self.bob["token"])[0], 404)

        seen = call("GET", "/payments", self.bob["token"])[1].get("payments") or []
        self.assertNotIn(payment_id, [p["id"] for p in seen])
        seen = call("GET", "/payments", self.alice["token"])[1].get("payments") or []
        self.assertIn(payment_id, [p["id"] for p in seen])

    def test_un_parametre_ajoute_ne_donne_pas_acces_aux_commandes_des_autres(self):
        _, order = self.order(self.alice, self.product())
        path = f"/orders?page=1%26user_id={self.alice['id']}"
        orders = call("GET", path, self.bob["token"])[1].get("orders") or []
        self.assertNotIn(order["id"], [o["id"] for o in orders])

    def test_un_compte_desactive_perd_son_acces_tout_de_suite(self):
        customer = new_customer()
        self.assertEqual(call("GET", "/auth/me", customer["token"])[0], 200)
        code, _ = call("PATCH", f"/users/{customer['id']}/toggle-status", self.admin)
        self.assertEqual(code, 200)
        self.assertEqual(call("GET", "/auth/me", customer["token"])[0], 401)

    def test_la_connexion_ne_revele_pas_si_un_compte_existe(self):
        answers = [
            call("POST", "/auth/login", body={"email": email, "password": "mauvais-mdp"})
            for email in (self.alice["email"], "personne@example.com")
        ]
        self.assertEqual(answers[0], answers[1])
        self.assertEqual(answers[0][0], 401)

    # ─── Prix et stock ─────────────────────────────────────────

    def test_le_prix_vient_du_catalogue(self):
        code, order = self.order(self.alice, self.product(price=450000), quantity=2)
        self.assertEqual(code, 201, order)
        self.assertEqual(order["total_amount"], 900000)
        self.assertEqual(order["currency"], "XOF")
        self.assertEqual(order["items"][0]["product_name"], "Produit de test")

    def test_le_montant_paye_vient_de_la_commande(self):
        _, order = self.order(self.alice, self.product(price=450000))
        code, data = self.pay(self.alice, order["id"])
        self.assertEqual(code, 200, data)
        self.assertEqual(data["payment"]["amount"], 450000)
        self.assertEqual(data["payment"]["currency"], "XOF")

    def test_on_ne_paie_pas_la_commande_d_un_autre(self):
        _, order = self.order(self.alice, self.product())
        self.assertEqual(self.pay(self.bob, order["id"])[0], 404)

    def test_le_stock_baisse_et_revient_si_la_commande_est_annulee(self):
        product_id = self.product(stock=10)
        _, order = self.order(self.alice, product_id, quantity=3)
        self.assertEqual(self.stock(product_id), 7)
        path = f"/orders/{order['id']}/status"
        self.assertEqual(call("PUT", path, self.admin, {"status": "cancelled"})[0], 200)
        self.assertEqual(self.stock(product_id), 10)
        # Une commande annulée le reste : sinon son stock serait compté deux fois.
        self.assertEqual(call("PUT", path, self.admin, {"status": "pending"})[0], 409)
        self.assertEqual(self.stock(product_id), 10)

    def test_commandes_refusees(self):
        product_id = self.product(stock=2)
        for name, quantity, expected in [("trop", 3, 409), ("zéro", 0, 400), ("négatif", -5, 400)]:
            with self.subTest(name):
                self.assertEqual(self.order(self.alice, product_id, quantity)[0], expected)
        with self.subTest("produit inconnu"):
            self.assertEqual(self.order(self.alice, str(uuid.uuid4()))[0], 409)
        with self.subTest("identifiant invalide"):
            self.assertEqual(self.order(self.alice, "x' OR 1=1")[0], 400)
        self.assertEqual(self.stock(product_id), 2)

    def test_le_dernier_article_n_est_vendu_qu_une_fois(self):
        product_id = self.product(stock=1)
        with ThreadPoolExecutor(8) as pool:
            codes = list(pool.map(lambda _: self.order(self.alice, product_id)[0], range(8)))
        self.assertEqual(sorted(codes), [201] + [409] * 7)
        self.assertEqual(self.stock(product_id), 0)


class ZRateLimitTest(unittest.TestCase):
    """En dernier (ordre alphabétique) : ce test épuise le quota de la minute."""

    def test_limite_de_requetes_meme_avec_une_adresse_falsifiee(self):
        codes = [
            call("GET", "/health", headers={"X-Forwarded-For": f"203.0.113.{i}"}, wait=False)[0]
            for i in range(105)
        ]
        self.assertIn(429, codes)


if __name__ == "__main__":
    unittest.main(verbosity=2)
