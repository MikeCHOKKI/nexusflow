<?php

declare(strict_types=1);

namespace NexusFlow\Tests;

use NexusFlow\Cart;
use NexusFlow\OrderException;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

final class CartTest extends TestCase
{
    private const ID = 'b0000000-0000-0000-0000-000000000001';

    public function testKeepsOnlyProductAndQuantity(): void
    {
        $cart = Cart::fromRequest([
            ['product_id' => self::ID, 'quantity' => 2, 'unit_price' => 1, 'product_name' => 'Faux nom'],
        ]);

        self::assertSame([['product_id' => self::ID, 'quantity' => 2]], $cart->toArray());
    }

    public function testMergesTheSameProduct(): void
    {
        $cart = Cart::fromRequest([
            ['product_id' => self::ID, 'quantity' => 2],
            ['product_id' => strtoupper(self::ID), 'quantity' => 3],
        ]);

        self::assertSame([['product_id' => self::ID, 'quantity' => 5]], $cart->toArray());
    }

    public static function invalidItems(): iterable
    {
        yield 'absent' => [null];
        yield 'vide' => [[]];
        yield 'pas une liste' => ['texte'];
        yield 'article illisible' => [['texte']];
        yield 'sans produit' => [[['quantity' => 1]]];
        yield 'identifiant falsifié' => [[['product_id' => "x' OR 1=1", 'quantity' => 1]]];
        yield 'quantité nulle' => [[['product_id' => self::ID, 'quantity' => 0]]];
        yield 'quantité négative' => [[['product_id' => self::ID, 'quantity' => -5]]];
        yield 'quantité décimale' => [[['product_id' => self::ID, 'quantity' => 1.5]]];
        yield 'quantité démesurée' => [[['product_id' => self::ID, 'quantity' => 1001]]];
        yield 'compensation négative' => [[
            ['product_id' => self::ID, 'quantity' => 5],
            ['product_id' => self::ID, 'quantity' => -4],
        ]];
    }

    #[DataProvider('invalidItems')]
    public function testRejects(mixed $items): void
    {
        try {
            Cart::fromRequest($items);
            self::fail('commande acceptée');
        } catch (OrderException $e) {
            self::assertSame(400, $e->httpStatus);
        }
    }
}
