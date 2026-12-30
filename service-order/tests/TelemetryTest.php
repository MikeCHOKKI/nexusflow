<?php

declare(strict_types=1);

use NexusFlow\Telemetry;
use PHPUnit\Framework\TestCase;

final class TelemetryTest extends TestCase
{
    public function testUneLigneEstUnObjetJsonAvecLesChampsCommuns(): void
    {
        $entry = json_decode(Telemetry::line('INFO', 'Commande créée', ['order_id' => 'c1']), true, flags: JSON_THROW_ON_ERROR);

        self::assertSame(['time', 'level', 'msg', 'service', 'order_id'], array_keys($entry));
        self::assertSame(['INFO', 'Commande créée', 'service-order'], [$entry['level'], $entry['msg'], $entry['service']]);
        self::assertMatchesRegularExpression('/^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{6}Z$/', $entry['time']);
    }

    public function testUneErreurNeRevelePasLesDonneesDuClient(): void
    {
        $described = Telemetry::describe($this->failFor('alice@example.com'));

        self::assertSame('RuntimeException: base injoignable', $described['error']);
        self::assertStringStartsWith('TelemetryTest.php:', $described['at']);
        self::assertStringNotContainsString('alice', implode($described));
    }

    public function testLesCommandesSontRegroupeesParRoute(): void
    {
        self::assertSame(
            'PUT /orders/{id}/payment',
            Telemetry::operation('PUT', '/orders/c0000000-0000-0000-0000-000000000001/payment'),
        );
    }

    private function failFor(string $email): RuntimeException
    {
        return new RuntimeException('base injoignable');
    }
}
