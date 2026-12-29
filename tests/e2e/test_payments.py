"""Paiements et remboursements vérifiés de l'extérieur, sur une pile démarrée."""

import uuid
from concurrent.futures import ThreadPoolExecutor

from api import COMPLETED, REFUNDED, ShopTest, call


class PaymentTest(ShopTest):
    def refund(self, payment_id, body=None):
        return call("POST", f"/payments/{payment_id}/refund", self.admin, body)

    def get_order(self, order_id):
        return call("GET", f"/orders/{order_id}", self.admin)[1]

    def test_une_commande_payee_est_confirmee_et_liee_a_son_paiement(self):
        order_id, payment_id = self.paid_order(self.alice)
        order = self.get_order(order_id)
        self.assertEqual((order["status"], order["payment_id"]), ("confirmed", payment_id))

    def test_une_commande_ne_se_paie_qu_une_fois(self):
        order_id, payment_id = self.paid_order(self.alice)
        code, data = self.pay(self.alice, order_id)
        self.assertEqual((code, data["payment"]["id"]), (200, payment_id))

    def test_huit_paiements_simultanes_n_en_font_qu_un(self):
        # Le prestataire simulé refuse un paiement sur dix : on recommence avec une
        # autre commande s'il a refusé le seul paiement lancé.
        for _ in range(6):
            _, order = self.order(self.alice, self.product())
            with ThreadPoolExecutor(8) as pool:
                list(pool.map(lambda _: self.pay(self.alice, order["id"]), range(8)))
            payments = call("GET", "/payments?limit=100", self.alice["token"])[1]["payments"]
            paid = [p for p in payments if p["order_id"] == order["id"] and p["status"] == COMPLETED]
            self.assertLessEqual(len(paid), 1)
            if paid:
                return
        self.fail("6 commandes de suite refusées par le prestataire")

    def test_remboursement_sans_motif_puis_nouveau_paiement(self):
        order_id, payment_id = self.paid_order(self.alice)
        code, data = self.refund(payment_id)
        self.assertEqual((code, data["payment"]["status"]), (200, REFUNDED))
        self.assertEqual(self.get_order(order_id)["status"], "refunded")

        # Rembourser deux fois ne rend pas l'argent deux fois et n'est pas une erreur.
        code, data = self.refund(payment_id, {"reason": "second clic"})
        self.assertEqual((code, data["payment"]["status"]), (200, REFUNDED))

        # Un remboursement bloquait tous les paiements suivants.
        self.paid_order(self.bob)

    def test_remboursement_impossible(self):
        self.assertEqual(self.refund(str(uuid.uuid4()))[0], 404)
        self.assertEqual(self.refund("inconnu")[0], 404)

    def test_une_commande_payee_se_rembourse_mais_ne_s_annule_pas(self):
        order_id, _ = self.paid_order(self.alice)
        path = f"/orders/{order_id}/status"
        for status in ("cancelled", "refunded"):
            with self.subTest(status):
                self.assertEqual(call("PUT", path, self.admin, {"status": status})[0], 409)
        self.assertEqual(self.get_order(order_id)["status"], "confirmed")
