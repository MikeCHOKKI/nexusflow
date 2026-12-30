<?php

declare(strict_types=1);

use NexusFlow\Health;
use NexusFlow\Metrics;
use PHPUnit\Framework\Attributes\DataProvider;
use PHPUnit\Framework\TestCase;

final class MonitoringTest extends TestCase
{
    private string $file;

    protected function setUp(): void
    {
        $this->file = tempnam(sys_get_temp_dir(), 'metrics');
    }

    protected function tearDown(): void
    {
        unlink($this->file);
    }

    #[DataProvider('states')]
    public function testLEtatDependDeCeQuiManque(bool $postgres, bool $redis, string $expected): void
    {
        $ask = static fn (bool $up) => static fn () => $up || throw new RuntimeException('injoignable');
        $health = Health::check(['postgres' => $ask($postgres)], ['redis' => $ask($redis)], new Metrics($this->file));

        self::assertSame($expected, $health['status']);
        self::assertSame(['postgres' => $postgres ? 'up' : 'down', 'redis' => $redis ? 'up' : 'down'], $health['dependencies']);
        self::assertStringContainsString('nexusflow_dependency_up{dependency="redis"} ' . (int) $redis, (new Metrics($this->file))->render());
    }

    public static function states(): array
    {
        return [
            'tout répond'       => [true, true, 'up'],
            'Redis manque'      => [true, false, 'degraded'],
            'PostgreSQL manque' => [false, true, 'down'],
            'tout manque'       => [false, false, 'down'],
        ];
    }

    public function testLesMesuresSurviventDUneRequeteALAutre(): void
    {
        (new Metrics($this->file))->request('POST /orders', '201', 0.03);
        (new Metrics($this->file))->request('POST /orders', '201', 0.7);
        $text = (new Metrics($this->file))->render();

        $series = 'operation="POST /orders",code="201"';
        self::assertStringContainsString("_bucket{{$series},le=\"0.025\"} 0\n", $text);
        self::assertStringContainsString("_bucket{{$series},le=\"0.05\"} 1\n", $text);
        self::assertStringContainsString("_bucket{{$series},le=\"+Inf\"} 2\n", $text);
        self::assertStringContainsString("_sum{{$series}} 0.73\n", $text);
        self::assertStringContainsString("_count{{$series}} 2\n", $text);
    }
}
