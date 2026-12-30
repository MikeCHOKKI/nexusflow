"""Les chiffres du tableau de bord sont comparés à ce que les tests viennent de faire."""

import unittest
from datetime import datetime, timezone

from api import ShopTest, call


class DashboardTest(ShopTest):
    def stats(self):
        code, data = call("GET", "/dashboard/stats", self.admin)
        self.assertEqual(code, 200, data)
        return data

    def test_le_chiffre_d_affaires_ne_compte_que_l_argent_encaisse(self):
        before = self.stats()
        self.order(self.alice, self.product(price=5000))
        self.assertEqual(self.stats()["totalRevenue"], before["totalRevenue"], "commande impayée")

        _, payment_id = self.paid_order(self.alice)
        self.assertEqual(self.stats()["totalRevenue"], before["totalRevenue"] + 5000, "commande payée")

        self.assertEqual(call("POST", f"/payments/{payment_id}/refund", self.admin)[0], 200)
        self.assertEqual(self.stats()["totalRevenue"], before["totalRevenue"], "commande remboursée")

    def test_les_commandes_sont_toutes_comptees(self):
        before = self.stats()
        product_id = self.product()
        for _ in range(3):
            self.assertEqual(self.order(self.alice, product_id)[0], 201)
        after = self.stats()
        self.assertEqual(after["totalOrders"], before["totalOrders"] + 3)

        self.assertEqual(len(after["ordersTrend"]), 7)
        today = after["ordersTrend"][-1]
        self.assertEqual(today["date"], datetime.now(timezone.utc).date().isoformat())
        self.assertEqual(today["count"], before["ordersTrend"][-1]["count"] + 3)

    def test_les_dernieres_commandes_portent_le_nom_du_client(self):
        _, order = self.order(self.alice, self.product())
        last = self.stats()["recentOrders"][0]
        self.assertEqual((last["id"], last["customer_name"]), (order["id"], "Alice Test"))
        self.assertIsNone(last["payment_id"])
        self.assertNotIn("paymentMethod", last)

    def test_l_etat_des_services_est_mesure(self):
        services = {s["name"]: s for s in self.stats()["services"]}
        self.assertEqual(
            sorted(services),
            ["api-gateway", "service-catalog", "service-notify", "service-order", "service-payment", "service-user"],
        )
        for service in services.values():
            self.assertEqual((service["status"], service["missing"]), ("up", []))
            self.assertGreaterEqual(service["latencyMs"], 0)

    def test_les_categories_viennent_du_catalogue(self):
        self.product()
        code, data = call("GET", "/products?limit=1", self.admin)
        self.assertEqual(code, 200, data)
        self.assertIn("Test", data["categories"])
        self.assertIn("Électronique", data["categories"])


if __name__ == "__main__":
    unittest.main()
