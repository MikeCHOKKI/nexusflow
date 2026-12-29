<?php

declare(strict_types=1);

namespace NexusFlow;

/**
 * Routeur HTTP simple.
 *
 * Associe les verbes et patterns d'URL aux méthodes du service.
 * Supporte les paramètres dynamiques dans l'URL : /orders/{id}
 */
class Router
{
    public function __construct(private readonly OrderService $service)
    {
    }

    /**
     * Traite une requête entrante.
     */
    public function dispatch(string $method, string $uri): void
    {
        // Nettoyer l'URI
        $uri = parse_url($uri, PHP_URL_PATH);
        $uri = '/' . trim($uri, '/');

        // POST /orders → createOrder
        if ($method === 'POST' && $uri === '/orders') {
            $this->handleCreateOrder();
            return;
        }

        // GET /orders → listOrders
        if ($method === 'GET' && $uri === '/orders') {
            $this->handleListOrders();
            return;
        }

        // GET /orders/stats → appelé par la passerelle, réservé à l'administrateur
        if ($method === 'GET' && $uri === '/orders/stats') {
            json_response($this->service->stats());
            return;
        }

        // GET /orders/{id} → getOrder
        if ($method === 'GET' && preg_match('#^/orders/([a-f0-9-]{36})$#i', $uri, $m)) {
            $this->handleGetOrder($m[1]);
            return;
        }

        // PUT /orders/{id}/status → updateOrderStatus
        if ($method === 'PUT' && preg_match('#^/orders/([a-f0-9-]{36})/status$#i', $uri, $m)) {
            $this->handleUpdateOrderStatus($m[1]);
            return;
        }

        // PUT /orders/{id}/payment et /orders/{id}/refund → appelés par la passerelle
        if ($method === 'PUT' && preg_match('#^/orders/([a-f0-9-]{36})/(payment|refund)$#i', $uri, $m)) {
            $this->handleOrderPayment($m[1], strtolower($m[2]));
            return;
        }

        json_response(null, 'Route non trouvée', 404);
    }

    // ─── Handlers ──────────────────────────────────────────────

    private function handleCreateOrder(): void
    {
        $body = get_json_body();

        validate_required($body, ['user_id', 'shipping_address']);

        $result = $this->service->createOrder(
            userId:          $body['user_id'],
            customerEmail:   $body['customer_email'] ?? '',
            customerName:    $body['customer_name'] ?? 'Client',
            cart:            Cart::fromRequest($body['items'] ?? null),
            shippingAddress: $body['shipping_address'],
        );

        json_response($result, null, 201);
    }

    private function handleGetOrder(string $id): void
    {
        $userId = $_GET['user_id'] ?? null;

        $order = $this->service->getOrder($id, $userId);

        if ($order === null) {
            json_response(null, 'Commande introuvable', 404);
        }

        json_response($order);
    }

    private function handleListOrders(): void
    {
        $page   = (int) ($_GET['page'] ?? 1);
        $limit  = (int) ($_GET['limit'] ?? 20);
        $userId = $_GET['user_id'] ?? null;
        $status = $_GET['status'] ?? null;

        [$orders, $total, $currentPage, $totalPages] = $this->service->listOrders(
            page:   $page,
            limit:  $limit,
            userId: $userId,
            status: $status,
        );

        json_response([
            'orders'      => $orders,
            'pagination'  => [
                'page'        => $currentPage,
                'limit'       => $limit,
                'total'       => $total,
                'total_pages' => $totalPages,
            ],
        ]);
    }

    private function handleUpdateOrderStatus(string $id): void
    {
        $body = get_json_body();
        validate_required($body, ['status']);

        $order = $this->service->updateOrderStatus($id, $body['status']);

        if ($order === null) {
            json_response(null, 'Commande introuvable', 404);
        }

        json_response($order);
    }

    private function handleOrderPayment(string $id, string $action): void
    {
        $body = get_json_body();
        validate_required($body, ['payment_id']);

        $changed = $action === 'payment'
            ? $this->service->recordPayment($id, $body['payment_id'])
            : $this->service->recordRefund($id, $body['payment_id']);

        if ($changed === null) {
            json_response(null, 'Commande introuvable', 404);
        }

        json_response(['changed' => $changed]);
    }
}
