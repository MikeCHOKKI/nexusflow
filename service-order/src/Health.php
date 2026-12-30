<?php

declare(strict_types=1);

namespace NexusFlow;

/** État du service, jugé en interrogeant ce dont il dépend. */
final class Health
{
    /**
     * @param array<string, callable> $required sans elles, le service ne peut rien faire
     * @param array<string, callable> $optional sans elles, il fait quand même son travail
     *
     * @return array{service: string, status: string, dependencies: array<string, string>}
     */
    public static function check(array $required, array $optional, Metrics $metrics = new Metrics()): array
    {
        $status = 'up';
        $dependencies = [];
        foreach ($required + $optional as $name => $ask) {
            try {
                $ask();
                $dependencies[$name] = 'up';
            } catch (\Throwable) {
                $dependencies[$name] = 'down';
                $status = isset($required[$name]) || $status === 'down' ? 'down' : 'degraded';
            }
            $metrics->dependency($name, $dependencies[$name] === 'up');
        }

        return ['service' => 'service-order', 'status' => $status, 'dependencies' => $dependencies];
    }
}
