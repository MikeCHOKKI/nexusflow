<?php

declare(strict_types=1);

namespace NexusFlow;

/**
 * Articles demandés par un client : un produit et une quantité, rien d'autre.
 * Un prix envoyé par le client est ignoré.
 */
final class Cart
{
    private const MAX_QUANTITY = 1000;
    private const UUID = '/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i';

    /** @param array<string, int> $quantities quantité par identifiant de produit */
    private function __construct(private readonly array $quantities)
    {
    }

    public static function fromRequest(mixed $items): self
    {
        if (!is_array($items) || $items === []) {
            throw new OrderException('La commande doit contenir au moins un article', 400);
        }

        $quantities = [];
        foreach ($items as $item) {
            $id = is_array($item) ? ($item['product_id'] ?? null) : null;
            $quantity = is_array($item) ? ($item['quantity'] ?? null) : null;
            if (!is_string($id) || preg_match(self::UUID, $id) !== 1) {
                throw new OrderException('Identifiant de produit invalide', 400);
            }
            $id = strtolower($id);
            $total = ($quantities[$id] ?? 0) + (is_int($quantity) ? $quantity : 0);
            if (!is_int($quantity) || $quantity < 1 || $total > self::MAX_QUANTITY) {
                throw new OrderException('La quantité doit être un entier entre 1 et ' . self::MAX_QUANTITY, 400);
            }
            $quantities[$id] = $total;
        }

        return new self($quantities);
    }

    /** @return list<array{product_id: string, quantity: int}> */
    public function toArray(): array
    {
        $items = [];
        foreach ($this->quantities as $id => $quantity) {
            $items[] = ['product_id' => (string) $id, 'quantity' => $quantity];
        }

        return $items;
    }
}
