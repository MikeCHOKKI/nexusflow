<?php

declare(strict_types=1);

namespace NexusFlow;

use PDO;

/**
 * Service métier des commandes.
 *
 * Gère le cycle de vie : création, consultation, listing, mise à jour de statut.
 * Calcule les totaux et publie les événements Redis.
 */
class OrderService
{
    /** Statuts définitifs : le stock d'une commande annulée a déjà été rendu. */
    private const FINAL_STATUSES = ['cancelled', 'refunded'];

    public function __construct(
        private readonly PDO $db,
        private readonly RedisPubSub $pubSub,
        private readonly CatalogClient $catalog,
    ) {
    }

    // ─── CREATE ────────────────────────────────────────────────

    /**
     * Crée une commande : le stock est réservé d'abord, et le catalogue fixe les
     * noms, les prix et la devise. Le stock est rendu si l'enregistrement échoue.
     *
     * @return array Données de la commande créée
     */
    public function createOrder(string $userId, string $customerEmail, string $customerName, Cart $cart, string $shippingAddress): array
    {
        $reserved = $this->catalog->reserve($cart->toArray());

        try {
            $order = $this->insertOrder($userId, $customerEmail, $customerName, $reserved, $shippingAddress);
        } catch (\Throwable $e) {
            $this->catalog->release($cart->toArray());
            throw $e;
        }

        // Après l'enregistrement : une notification perdue n'annule pas la commande.
        try {
            $this->pubSub->orderCreated($order['id'], $userId, $customerEmail, $order['total_amount'], $order['currency'], $order['items'], $customerName);
        } catch (\Throwable $e) {
            Telemetry::log('WARN', 'notification non envoyée', ['order_id' => $order['id']] + Telemetry::describe($e));
        }

        return $order;
    }

    private function insertOrder(string $userId, string $customerEmail, string $customerName, array $reserved, string $shippingAddress): array
    {
        $currency = $reserved[0]['currency'];
        $items = array_map(static fn (array $item): array => [
            'product_id'   => $item['product_id'],
            'product_name' => $item['name'],
            'quantity'     => $item['quantity'],
            'unit_price'   => $item['price'],
            'total_price'  => $item['price'] * $item['quantity'],
        ], $reserved);
        $totalAmount = (float) array_sum(array_column($items, 'total_price'));

        $this->db->beginTransaction();

        try {
            $stmt = $this->db->prepare(
                "INSERT INTO orders.orders (user_id, total_amount, currency, shipping_address, customer_email, customer_name)
                 VALUES (:user_id, :total_amount, :currency, :shipping_address, :customer_email, :customer_name)
                 RETURNING id, created_at, updated_at"
            );
            $stmt->execute([
                'user_id'          => $userId,
                'total_amount'     => $totalAmount,
                'currency'         => $currency,
                'shipping_address' => $shippingAddress,
                'customer_email'   => $customerEmail,
                'customer_name'    => $customerName,
            ]);
            $order = $stmt->fetch();

            $itemStmt = $this->db->prepare(
                "INSERT INTO orders.order_items (order_id, product_id, product_name, quantity, unit_price, total_price)
                 VALUES (:order_id, :product_id, :product_name, :quantity, :unit_price, :total_price)"
            );
            foreach ($items as $item) {
                $itemStmt->execute(['order_id' => $order['id'], ...$item]);
            }

            $this->db->commit();
        } catch (\Throwable $e) {
            $this->db->rollBack();
            throw $e;
        }

        return [
            'id'               => $order['id'],
            'user_id'          => $userId,
            'items'            => $items,
            'total_amount'     => $totalAmount,
            'currency'         => $currency,
            'status'           => 'pending',
            'shipping_address' => $shippingAddress,
            'payment_id'       => null,
            'created_at'       => $order['created_at'],
            'updated_at'       => $order['updated_at'],
        ];
    }

    // ─── GET ───────────────────────────────────────────────────

    /**
     * Récupère une commande avec ses items.
     *
     * @param string      $id     UUID de la commande
     * @param string|null $userId Filtre optionnel par utilisateur
     *
     * @return array|null Données de la commande ou null si introuvable
     */
    public function getOrder(string $id, ?string $userId = null): ?array
    {
        $sql = "SELECT id, user_id, total_amount, currency, status::text, shipping_address,
                       payment_id, customer_email, customer_name, created_at, updated_at
                FROM orders.orders
                WHERE id = :id";

        $params = ['id' => $id];

        if ($userId !== null) {
            $sql .= " AND user_id = :user_id";
            $params['user_id'] = $userId;
        }

        $stmt = $this->db->prepare($sql);
        $stmt->execute($params);
        $order = $stmt->fetch();

        if (!$order) {
            return null;
        }

        // Récupérer les items
        $itemStmt = $this->db->prepare(
            "SELECT product_id, product_name, quantity,
                    CAST(unit_price AS DOUBLE PRECISION) AS unit_price,
                    CAST(total_price AS DOUBLE PRECISION) AS total_price
             FROM orders.order_items
             WHERE order_id = :order_id
             ORDER BY id"
        );
        $itemStmt->execute(['order_id' => $id]);
        $items = $itemStmt->fetchAll();

        return [
            'id'               => $order['id'],
            'user_id'          => $order['user_id'],
            'items'            => $items,
            'total_amount'     => (float) $order['total_amount'],
            'currency'         => $order['currency'],
            'status'           => $order['status'],
            'shipping_address' => $order['shipping_address'],
            'payment_id'       => $order['payment_id'],
            'customer_email'   => $order['customer_email'] ?? '',
            'customer_name'    => $order['customer_name'] ?? 'Client',
            'created_at'       => $order['created_at'],
            'updated_at'       => $order['updated_at'],
        ];
    }

    // ─── LIST ──────────────────────────────────────────────────

    /**
     * Liste les commandes avec pagination et filtres optionnels.
     *
     * @param int         $page   Numéro de page (1-based)
     * @param int         $limit  Éléments par page (max 100)
     * @param string|null $userId Filtre par utilisateur
     * @param string|null $status Filtre par statut
     *
     * @return array [$orders, $total, $page, $totalPages]
     */
    public function listOrders(int $page = 1, int $limit = 20, ?string $userId = null, ?string $status = null): array
    {
        $page  = max(1, $page);
        $limit = min(100, max(1, $limit));
        $offset = ($page - 1) * $limit;

        // Construction des conditions
        $conditions = [];
        $params = [];

        if ($userId !== null) {
            $conditions[] = "o.user_id = :user_id";
            $params['user_id'] = $userId;
        }

        if ($status !== null && validate_order_status($status)) {
            $conditions[] = "o.status = :status::orders.order_status";
            $params['status'] = $status;
        }

        $where = $conditions !== [] ? 'WHERE ' . implode(' AND ', $conditions) : '';

        // Total pour pagination
        $countStmt = $this->db->prepare("SELECT COUNT(*) FROM orders.orders o $where");
        $countStmt->execute($params);
        $total = (int) $countStmt->fetchColumn();
        $totalPages = (int) ceil($total / $limit);

        // Requête principale
        $sql = "SELECT o.id, o.user_id,
                       CAST(o.total_amount AS DOUBLE PRECISION) AS total_amount,
                       o.currency, o.status::text, o.shipping_address,
                       o.payment_id, o.customer_email, o.customer_name,
                       o.created_at, o.updated_at
                FROM orders.orders o
                $where
                ORDER BY o.created_at DESC
                LIMIT :limit OFFSET :offset";

        // Les params LIMIT/OFFSET doivent être passés comme entiers
        $stmt = $this->db->prepare($sql);
        foreach ($params as $key => $val) {
            $stmt->bindValue(":$key", $val);
        }
        $stmt->bindValue(':limit', $limit, PDO::PARAM_INT);
        $stmt->bindValue(':offset', $offset, PDO::PARAM_INT);
        $stmt->execute();

        $orders = $stmt->fetchAll();

        // Charger les items pour chaque commande
        if ($orders !== []) {
            $orderIds = array_column($orders, 'id');
            $placeholders = implode(',', array_fill(0, count($orderIds), '?'));

            $itemStmt = $this->db->prepare(
                "SELECT order_id, product_id, product_name, quantity,
                        CAST(unit_price AS DOUBLE PRECISION) AS unit_price,
                        CAST(total_price AS DOUBLE PRECISION) AS total_price
                 FROM orders.order_items
                 WHERE order_id IN ($placeholders)
                 ORDER BY id"
            );
            $itemStmt->execute($orderIds);
            $allItems = $itemStmt->fetchAll();

            // Grouper les items par order_id
            $itemsByOrder = [];
            foreach ($allItems as $item) {
                $itemsByOrder[$item['order_id']][] = $item;
            }

            foreach ($orders as &$order) {
                $order['items'] = $itemsByOrder[$order['id']] ?? [];
                $order['total_amount'] = (float) $order['total_amount'];
            }
            unset($order);
        }

        return [$orders, $total, $page, $totalPages];
    }

    // ─── STATS ─────────────────────────────────────────────────

    /**
     * Compte toutes les commandes, et celles de chacun des 7 derniers jours (UTC).
     *
     * @return array{total: int, by_day: list<array{date: string, count: int}>}
     */
    public function stats(): array
    {
        $byDay = $this->db->query(
            "SELECT to_char(day, 'YYYY-MM-DD') AS date, COUNT(o.id) AS count
             FROM generate_series(CURRENT_DATE - 6, CURRENT_DATE, INTERVAL '1 day') AS day
             LEFT JOIN orders.orders o ON o.created_at >= day AND o.created_at < day + INTERVAL '1 day'
             GROUP BY day
             ORDER BY day"
        )->fetchAll();

        return [
            'total'  => (int) $this->db->query('SELECT COUNT(*) FROM orders.orders')->fetchColumn(),
            'by_day' => $byDay,
        ];
    }

    // ─── UPDATE STATUS ─────────────────────────────────────────

    /**
     * Met à jour le statut d'une commande.
     *
     * Publie un événement order.status_changed sur Redis.
     *
     * @param string $id     UUID de la commande
     * @param string $status Nouveau statut
     *
     * @return array|null Données mises à jour ou null si introuvable
     */
    public function updateOrderStatus(string $id, string $status): ?array
    {
        if (!validate_order_status($status)) {
            throw new OrderException("Statut invalide : $status", 400);
        }
        if ($status === 'refunded') {
            throw new OrderException('Une commande devient remboursée par le remboursement de son paiement', 409);
        }

        // FOR UPDATE : deux annulations simultanées rendraient le stock deux fois.
        $this->db->beginTransaction();
        $current = $this->lockOrder($id);

        if (!$current) {
            $this->db->rollBack();
            return null;
        }

        $oldStatus      = $current['status'];
        if (in_array($oldStatus, self::FINAL_STATUSES, true)) {
            $this->db->rollBack();
            throw new OrderException("Commande déjà close ($oldStatus)", 409);
        }
        if ($status === 'cancelled' && $current['payment_id'] !== null) {
            $this->db->rollBack();
            throw new OrderException('Commande déjà payée : il faut la rembourser', 409);
        }
        $userId         = $current['user_id'];
        $customerEmail  = $current['customer_email'] ?? '';
        $customerName   = $current['customer_name'] ?? 'Client';

        // Mettre à jour
        $updateStmt = $this->db->prepare(
            "UPDATE orders.orders
             SET status = :status::orders.order_status, updated_at = NOW()
             WHERE id = :id
             RETURNING id, user_id,
                       CAST(total_amount AS DOUBLE PRECISION) AS total_amount,
                       currency, status::text, shipping_address,
                       payment_id, customer_email, customer_name,
                       created_at, updated_at"
        );
        $updateStmt->execute([
            'id'     => $id,
            'status' => $status,
        ]);

        $order = $updateStmt->fetch();
        $this->db->commit();

        // Récupérer les items
        $itemStmt = $this->db->prepare(
            "SELECT product_id, product_name, quantity,
                    CAST(unit_price AS DOUBLE PRECISION) AS unit_price,
                    CAST(total_price AS DOUBLE PRECISION) AS total_price
             FROM orders.order_items
             WHERE order_id = :order_id
             ORDER BY id"
        );
        $itemStmt->execute(['order_id' => $id]);
        $order['items'] = $itemStmt->fetchAll();

        if ($status === 'cancelled') {
            $this->catalog->release(array_map(static fn (array $item): array => [
                'product_id' => $item['product_id'],
                'quantity'   => $item['quantity'],
            ], $order['items']));
        }

        try {
            $this->pubSub->orderStatusChanged($id, $userId, $customerEmail, $customerName, $oldStatus, $status);
        } catch (\Throwable $e) {
            Telemetry::log('WARN', 'notification non envoyée', ['order_id' => $id] + Telemetry::describe($e));
        }

        return $order;
    }

    // ─── PAIEMENT ──────────────────────────────────────────────

    /**
     * Lie une commande à son paiement accepté et la confirme.
     *
     * @return bool|null Vrai si ce rappel a créé le lien, faux s'il existait déjà, null si commande introuvable
     */
    public function recordPayment(string $id, string $paymentId): ?bool
    {
        return $this->changeLocked($id, function (array $current) use ($id, $paymentId): bool {
            if ($current['payment_id'] === $paymentId) {
                return false;
            }
            if ($current['payment_id'] !== null || in_array($current['status'], self::FINAL_STATUSES, true)) {
                throw new OrderException("Commande close ou déjà payée ({$current['status']})", 409);
            }
            $this->db->prepare(
                "UPDATE orders.orders
                 SET payment_id = :payment_id, updated_at = NOW(),
                     status = CASE WHEN status = 'pending' THEN 'confirmed' ELSE status END
                 WHERE id = :id"
            )->execute(['id' => $id, 'payment_id' => $paymentId]);

            return true;
        });
    }

    /**
     * Marque une commande comme remboursée et prévient le client. Le stock ne
     * revient pas : rien ne dit que les articles ont été rendus (ADR 003).
     */
    public function recordRefund(string $id, string $paymentId): ?bool
    {
        $customer = [];
        $changed = $this->changeLocked($id, function (array $current) use ($id, $paymentId, &$customer): bool {
            // Commande close : déjà remboursée, ou annulée pendant le paiement.
            if (in_array($current['status'], self::FINAL_STATUSES, true)) {
                return false;
            }
            if ($current['payment_id'] !== null && $current['payment_id'] !== $paymentId) {
                throw new OrderException('Ce paiement n\'est pas celui de la commande', 409);
            }
            $customer = $current;
            $this->db->prepare(
                "UPDATE orders.orders SET payment_id = :payment_id, status = 'refunded', updated_at = NOW() WHERE id = :id"
            )->execute(['id' => $id, 'payment_id' => $paymentId]);

            return true;
        });

        if ($changed) {
            try {
                $this->pubSub->orderStatusChanged($id, $customer['user_id'], $customer['customer_email'] ?? '', $customer['customer_name'] ?? 'Client', $customer['status'], 'refunded');
            } catch (\Throwable $e) {
                Telemetry::log('WARN', 'notification non envoyée', ['order_id' => $id] + Telemetry::describe($e));
            }
        }

        return $changed;
    }

    /** Verrouille une commande jusqu'à la fin de la transaction. */
    private function lockOrder(string $id): array|false
    {
        $stmt = $this->db->prepare(
            "SELECT id, user_id, status::text, payment_id, customer_email, customer_name
             FROM orders.orders WHERE id = :id FOR UPDATE"
        );
        $stmt->execute(['id' => $id]);

        return $stmt->fetch();
    }

    /** @param callable(array): bool $change */
    private function changeLocked(string $id, callable $change): ?bool
    {
        $this->db->beginTransaction();
        try {
            $current = $this->lockOrder($id);
            $changed = $current ? $change($current) : null;
            $this->db->commit();

            return $changed;
        } catch (\Throwable $e) {
            $this->db->rollBack();
            throw $e;
        }
    }
}
