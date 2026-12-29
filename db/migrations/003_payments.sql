-- =============================================================
-- NexusFlow — Migration 003 : les paiements vivent dans PostgreSQL
--
-- À partir d'ici, une migration doit pouvoir être rejouée sans effet : le
-- service « migrate » de docker-compose.yml les relance à chaque démarrage.
-- =============================================================

ALTER TABLE payments.payments
    ADD COLUMN IF NOT EXISTS refund_reason TEXT;

-- Une commande n'a qu'un paiement en cours ou accepté. Un paiement refusé ou
-- remboursé n'est pas compté, pour permettre un nouvel essai après un refus.
CREATE UNIQUE INDEX IF NOT EXISTS one_active_payment_per_order
    ON payments.payments (order_id)
    WHERE status IN ('initiated', 'processing', 'completed');
