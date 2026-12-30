<?php

declare(strict_types=1);

namespace NexusFlow;

/** Réserve et rend le stock auprès du service catalogue, seul maître des prix. */
class CatalogClient
{
    private const TIMEOUT_SECONDS = 5;

    public function __construct(private readonly string $baseUrl)
    {
    }

    /**
     * @param list<array{product_id: string, quantity: int}> $items
     *
     * @return list<array{product_id: string, name: string, price: float, currency: string, quantity: int}>
     */
    public function reserve(array $items): array
    {
        [$status, $body] = $this->post('/reserve', $items);
        if ($status === 409) {
            throw new OrderException((string) ($body['detail'] ?? 'Stock insuffisant'), 409);
        }
        if ($status !== 200 || !isset($body['items'])) {
            throw new OrderException('Catalogue indisponible, commande non enregistrée', 503);
        }

        return $body['items'];
    }

    /** @param list<array{product_id: string, quantity: int}> $items */
    public function release(array $items): void
    {
        [$status] = $this->post('/release', $items);
        if ($status !== 204) {
            // Pas d'exception : la commande est déjà annulée. Le stock est à corriger à la main.
            Telemetry::log('ERROR', 'stock non rendu', ['code' => $status, 'items' => $items]);
        }
    }

    /** @return array{0: int, 1: array<string, mixed>} */
    private function post(string $path, array $items): array
    {
        $context = stream_context_create(['http' => [
            'method'        => 'POST',
            'header'        => ['Content-Type: application/json', 'X-Request-ID: ' . Telemetry::requestId()],
            'content'       => json_encode(['items' => $items], JSON_THROW_ON_ERROR),
            'timeout'       => self::TIMEOUT_SECONDS,
            'ignore_errors' => true,
        ]]);
        $raw = @file_get_contents($this->baseUrl . $path, false, $context);
        if ($raw === false) {
            return [0, []];
        }
        preg_match('#^HTTP/\S+ (\d{3})#', $http_response_header[0] ?? '', $match);

        return [(int) ($match[1] ?? 0), json_decode($raw, true) ?? []];
    }
}
