<?php

declare(strict_types=1);

/**
 * NexusFlow — Order Service Entry Point
 *
 * Point d'entrée du serveur PHP built-in (php -S 0.0.0.0:50053 server.php).
 * Route les requêtes HTTP vers le routeur REST.
 *
 * Usage :
 *   php -S 0.0.0.0:50053 server.php
 */

// ─── Autoload ─────────────────────────────────────────────────
$autoload = __DIR__ . '/vendor/autoload.php';
if (!file_exists($autoload)) {
    http_response_code(500);
    echo json_encode([
        'success' => false,
        'error'   => 'Vendor autoload introuvable. Lancez "composer install"',
    ]);
    exit(1);
}

require_once $autoload;

// ─── Configuration ────────────────────────────────────────────
$config = require __DIR__ . '/config.php';

// ─── État et mesures (avant routing) ─────────────────────────────
$uri = parse_url($_SERVER['REQUEST_URI'] ?? '/', PHP_URL_PATH);

if ($uri === '/health') {
    $health = NexusFlow\Health::check([
        'postgres' => static fn () => NexusFlow\Database::getInstance()->query('SELECT 1'),
    ], [
        'redis' => static fn () => (new NexusFlow\RedisPubSub())->ping(),
    ]);
    http_response_code($health['status'] === 'down' ? 503 : 200);
    header('Content-Type: application/json');
    echo json_encode($health);
    exit;
}

// L'état des dépendances vient du dernier /health, que Docker appelle toutes les
// 10 s : ce serveur traite une demande à la fois, une attente ici bloquerait les
// commandes.
if ($uri === '/metrics') {
    header('Content-Type: text/plain; version=0.0.4; charset=utf-8');
    echo (new NexusFlow\Metrics())->render();
    exit;
}

NexusFlow\Telemetry::observe($_SERVER['REQUEST_METHOD'], $uri, $_SERVER['HTTP_X_REQUEST_ID'] ?? '');

// ─── CORS Headers (dev) ───────────────────────────────────────
header('Access-Control-Allow-Origin: *');
header('Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS');
header('Access-Control-Allow-Headers: Content-Type, Authorization');

if ($_SERVER['REQUEST_METHOD'] === 'OPTIONS') {
    http_response_code(204);
    exit;
}

// ─── Routing ──────────────────────────────────────────────────
try {
    $router = new NexusFlow\Router(new NexusFlow\OrderService(
        NexusFlow\Database::getInstance(),
        new NexusFlow\RedisPubSub(),
        new NexusFlow\CatalogClient($config['services']['catalog']['url']),
    ));
    $router->dispatch($_SERVER['REQUEST_METHOD'], $_SERVER['REQUEST_URI']);
} catch (NexusFlow\OrderException $e) {
    json_response(null, $e->getMessage(), $e->httpStatus);
} catch (\Throwable $e) {
    NexusFlow\Telemetry::log('ERROR', 'unexpected error', NexusFlow\Telemetry::describe($e));
    http_response_code(500);
    header('Content-Type: application/json; charset=utf-8');

    $error = $config['app']['debug']
        ? $e->getMessage() . ' in ' . $e->getFile() . ':' . $e->getLine()
        : 'Erreur interne du serveur';

    echo json_encode([
        'success' => false,
        'error'   => $error,
    ]);
}
