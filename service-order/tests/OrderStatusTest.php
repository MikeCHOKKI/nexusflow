<?php

declare(strict_types=1);

namespace NexusFlow\Tests;

use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

/** Les statuts acceptés doivent rester ceux du type SQL orders.order_status. */
final class OrderStatusTest extends TestCase
{
    public static function statuses(): iterable
    {
        foreach (['pending', 'confirmed', 'processing', 'shipped', 'delivered', 'cancelled', 'refunded'] as $status) {
            yield $status => [$status, true];
        }
        yield 'inconnu' => ['payee', false];
        yield 'casse différente' => ['Pending', false];
        yield 'vide' => ['', false];
    }

    #[DataProvider('statuses')]
    public function testStatus(string $status, bool $accepted): void
    {
        self::assertSame($accepted, validate_order_status($status));
    }
}
