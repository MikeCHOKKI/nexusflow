-- =============================================================
-- NexusFlow — Seed Data
-- =============================================================

-- ─── Users ───────────────────────────────────────────────────
-- Password: "password123" (bcrypt hash)
INSERT INTO users.users (id, email, password, name, role) VALUES
    ('a0000000-0000-0000-0000-000000000001', 'admin@nexusflow.local',
     '$2b$12$sddEUBAmmovyl24OnWi9.OvFYln2LjBRgWNwBFH.7JuJ8hJb2YO/C',
     'Admin Nexus', 'admin'),
    ('a0000000-0000-0000-0000-000000000002', 'alice@example.com',
     '$2b$12$sddEUBAmmovyl24OnWi9.OvFYln2LjBRgWNwBFH.7JuJ8hJb2YO/C',
     'Alice Koné', 'customer'),
    ('a0000000-0000-0000-0000-000000000003', 'bob@example.com',
     '$2b$12$sddEUBAmmovyl24OnWi9.OvFYln2LjBRgWNwBFH.7JuJ8hJb2YO/C',
     'Bob Traoré', 'customer')
ON CONFLICT (id) DO NOTHING;

-- ─── Products ────────────────────────────────────────────────
INSERT INTO catalog.products (id, name, description, price, currency, category, stock) VALUES
    ('b0000000-0000-0000-0000-000000000001', 'Smartphone Pro X',
     'Smartphone 6.7" 256Go, caméra 108MP, batterie 5000mAh', 450000, 'XOF', 'Électronique', 50),
    ('b0000000-0000-0000-0000-000000000002', 'Laptop UltraBook',
     'Intel i7, 16Go RAM, 512Go SSD, écran 15.6" FHD', 850000, 'XOF', 'Électronique', 30),
    ('b0000000-0000-0000-0000-000000000003', 'Casque Audio BT',
     'Casque sans fil, réduction bruit active, 30h autonomie', 75000, 'XOF', 'Audio', 100),
    ('b0000000-0000-0000-0000-000000000004', 'Montre Connectée',
     'Fitness tracker, GPS, cardio, 14 jours autonomie', 95000, 'XOF', 'Accessoires', 75),
    ('b0000000-0000-0000-0000-000000000005', 'Enceinte Portable',
     'Bluetooth 5.3, 360°, IPX7, 20h batterie', 55000, 'XOF', 'Audio', 60)
ON CONFLICT (id) DO NOTHING;

-- ─── Orders ──────────────────────────────────────────────────
-- Réparties sur une semaine et dans tous les états, pour que le tableau de bord
-- montre autre chose qu'une seule journée.
INSERT INTO orders.orders (id, user_id, total_amount, currency, status, shipping_address, payment_id,
                           customer_email, customer_name, created_at)
VALUES
    ('c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000002', 525000, 'XOF', 'delivered', 'Cotonou, Bénin — Quartier Haie Vive',
     'd0000000-0000-0000-0000-000000000001', 'alice@example.com', 'Alice Koné', NOW() - INTERVAL '6 days'),
    ('c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000003', 850000, 'XOF', 'processing', 'Dakar, Sénégal — Sacré Cœur 3',
     'd0000000-0000-0000-0000-000000000002', 'bob@example.com', 'Bob Traoré', NOW() - INTERVAL '1 day'),
    ('c0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000002', 110000, 'XOF', 'delivered', 'Cotonou, Bénin — Quartier Haie Vive',
     'd0000000-0000-0000-0000-000000000003', 'alice@example.com', 'Alice Koné', NOW() - INTERVAL '5 days'),
    ('c0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000003', 95000, 'XOF', 'refunded', 'Dakar, Sénégal — Sacré Cœur 3',
     'd0000000-0000-0000-0000-000000000004', 'bob@example.com', 'Bob Traoré', NOW() - INTERVAL '5 days'),
    ('c0000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000002', 170000, 'XOF', 'shipped', 'Cotonou, Bénin — Quartier Haie Vive',
     'd0000000-0000-0000-0000-000000000005', 'alice@example.com', 'Alice Koné', NOW() - INTERVAL '3 days'),
    ('c0000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000003', 450000, 'XOF', 'shipped', 'Dakar, Sénégal — Sacré Cœur 3',
     'd0000000-0000-0000-0000-000000000006', 'bob@example.com', 'Bob Traoré', NOW() - INTERVAL '3 days'),
    ('c0000000-0000-0000-0000-000000000007', 'a0000000-0000-0000-0000-000000000002', 850000, 'XOF', 'cancelled', 'Cotonou, Bénin — Quartier Haie Vive',
     NULL, 'alice@example.com', 'Alice Koné', NOW() - INTERVAL '3 days'),
    ('c0000000-0000-0000-0000-000000000008', 'a0000000-0000-0000-0000-000000000003', 150000, 'XOF', 'confirmed', 'Dakar, Sénégal — Sacré Cœur 3',
     'd0000000-0000-0000-0000-000000000008', 'bob@example.com', 'Bob Traoré', NOW() - INTERVAL '2 days'),
    ('c0000000-0000-0000-0000-000000000009', 'a0000000-0000-0000-0000-000000000002', 55000, 'XOF', 'confirmed', 'Cotonou, Bénin — Quartier Haie Vive',
     'd0000000-0000-0000-0000-000000000009', 'alice@example.com', 'Alice Koné', NOW() - INTERVAL '1 day'),
    ('c0000000-0000-0000-0000-000000000010', 'a0000000-0000-0000-0000-000000000003', 95000, 'XOF', 'pending', 'Dakar, Sénégal — Sacré Cœur 3',
     NULL, 'bob@example.com', 'Bob Traoré', NOW() - INTERVAL '2 hours'),
    ('c0000000-0000-0000-0000-000000000011', 'a0000000-0000-0000-0000-000000000002', 450000, 'XOF', 'pending', 'Cotonou, Bénin — Quartier Haie Vive',
     NULL, 'alice@example.com', 'Alice Koné', NOW() - INTERVAL '1 hour')
ON CONFLICT (id) DO NOTHING;

-- Identifiants fixes : sans eux, relancer le script dupliquait les articles.
INSERT INTO orders.order_items (id, order_id, product_id, product_name, quantity, unit_price, total_price)
VALUES
    ('e0000000-0000-0000-0000-000000000001', 'c0000000-0000-0000-0000-000000000001',
     'b0000000-0000-0000-0000-000000000001', 'Smartphone Pro X', 1, 450000, 450000),
    ('e0000000-0000-0000-0000-000000000002', 'c0000000-0000-0000-0000-000000000001',
     'b0000000-0000-0000-0000-000000000003', 'Casque Audio BT', 1, 75000, 75000),
    ('e0000000-0000-0000-0000-000000000003', 'c0000000-0000-0000-0000-000000000002',
     'b0000000-0000-0000-0000-000000000002', 'Laptop UltraBook', 1, 850000, 850000),
    ('e0000000-0000-0000-0000-000000000004', 'c0000000-0000-0000-0000-000000000003',
     'b0000000-0000-0000-0000-000000000005', 'Enceinte Portable', 2, 55000, 110000),
    ('e0000000-0000-0000-0000-000000000005', 'c0000000-0000-0000-0000-000000000004',
     'b0000000-0000-0000-0000-000000000004', 'Montre Connectée', 1, 95000, 95000),
    ('e0000000-0000-0000-0000-000000000006', 'c0000000-0000-0000-0000-000000000005',
     'b0000000-0000-0000-0000-000000000004', 'Montre Connectée', 1, 95000, 95000),
    ('e0000000-0000-0000-0000-000000000007', 'c0000000-0000-0000-0000-000000000005',
     'b0000000-0000-0000-0000-000000000003', 'Casque Audio BT', 1, 75000, 75000),
    ('e0000000-0000-0000-0000-000000000008', 'c0000000-0000-0000-0000-000000000006',
     'b0000000-0000-0000-0000-000000000001', 'Smartphone Pro X', 1, 450000, 450000),
    ('e0000000-0000-0000-0000-000000000009', 'c0000000-0000-0000-0000-000000000007',
     'b0000000-0000-0000-0000-000000000002', 'Laptop UltraBook', 1, 850000, 850000),
    ('e0000000-0000-0000-0000-000000000010', 'c0000000-0000-0000-0000-000000000008',
     'b0000000-0000-0000-0000-000000000003', 'Casque Audio BT', 2, 75000, 150000),
    ('e0000000-0000-0000-0000-000000000011', 'c0000000-0000-0000-0000-000000000009',
     'b0000000-0000-0000-0000-000000000005', 'Enceinte Portable', 1, 55000, 55000),
    ('e0000000-0000-0000-0000-000000000012', 'c0000000-0000-0000-0000-000000000010',
     'b0000000-0000-0000-0000-000000000004', 'Montre Connectée', 1, 95000, 95000),
    ('e0000000-0000-0000-0000-000000000013', 'c0000000-0000-0000-0000-000000000011',
     'b0000000-0000-0000-0000-000000000001', 'Smartphone Pro X', 1, 450000, 450000)
ON CONFLICT (id) DO NOTHING;

-- ─── Payments ────────────────────────────────────────────────
INSERT INTO payments.payments (id, order_id, user_id, amount, currency, method, status, transaction_ref, created_at)
VALUES
    ('d0000000-0000-0000-0000-000000000001', 'c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000002',
     525000, 'XOF', 'wave', 'completed', 'SEED-001', NOW() - INTERVAL '6 days'),
    ('d0000000-0000-0000-0000-000000000002', 'c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000003',
     850000, 'XOF', 'orange_money', 'completed', 'SEED-002', NOW() - INTERVAL '1 day'),
    ('d0000000-0000-0000-0000-000000000003', 'c0000000-0000-0000-0000-000000000003', 'a0000000-0000-0000-0000-000000000002',
     110000, 'XOF', 'mtn_momo', 'completed', 'SEED-003', NOW() - INTERVAL '5 days'),
    ('d0000000-0000-0000-0000-000000000004', 'c0000000-0000-0000-0000-000000000004', 'a0000000-0000-0000-0000-000000000003',
     95000, 'XOF', 'visa', 'refunded', 'SEED-004', NOW() - INTERVAL '5 days'),
    ('d0000000-0000-0000-0000-000000000005', 'c0000000-0000-0000-0000-000000000005', 'a0000000-0000-0000-0000-000000000002',
     170000, 'XOF', 'wave', 'completed', 'SEED-005', NOW() - INTERVAL '3 days'),
    ('d0000000-0000-0000-0000-000000000006', 'c0000000-0000-0000-0000-000000000006', 'a0000000-0000-0000-0000-000000000003',
     450000, 'XOF', 'mastercard', 'completed', 'SEED-006', NOW() - INTERVAL '3 days'),
    ('d0000000-0000-0000-0000-000000000008', 'c0000000-0000-0000-0000-000000000008', 'a0000000-0000-0000-0000-000000000003',
     150000, 'XOF', 'wave', 'completed', 'SEED-008', NOW() - INTERVAL '2 days'),
    ('d0000000-0000-0000-0000-000000000009', 'c0000000-0000-0000-0000-000000000009', 'a0000000-0000-0000-0000-000000000002',
     55000, 'XOF', 'orange_money', 'completed', 'SEED-009', NOW() - INTERVAL '1 day'),
    ('d0000000-0000-0000-0000-000000000010', 'c0000000-0000-0000-0000-000000000010', 'a0000000-0000-0000-0000-000000000003',
     95000, 'XOF', 'mtn_momo', 'failed', 'SEED-010', NOW() - INTERVAL '2 hours')
ON CONFLICT (id) DO NOTHING;
