<?php

declare(strict_types=1);

namespace NexusFlow;

/**
 * Mesures au format Prometheus, avec les noms des services Go et Python.
 *
 * PHP oublie tout entre deux requêtes : les compteurs sont gardés dans un fichier
 * verrouillé. Une bibliothèque demanderait en plus une extension PHP ou Redis,
 * dont les mesures doivent justement survivre à la panne.
 */
final class Metrics
{
    private const BUCKETS = ['0.005', '0.01', '0.025', '0.05', '0.1', '0.25', '0.5', '1', '2.5', '5', '10'];

    public function __construct(private readonly string $file = '/tmp/nexusflow-metrics.json')
    {
    }

    public function request(string $operation, string $code, float $seconds): void
    {
        $labels = sprintf('operation="%s",code="%s"', addcslashes($operation, "\\\"\n"), $code);
        $this->update(static function (array $data) use ($labels, $seconds): array {
            $series = $data['requests'][$labels] ?? ['buckets' => array_fill(0, count(self::BUCKETS), 0), 'sum' => 0, 'count' => 0];
            foreach (self::BUCKETS as $i => $limit) {
                $series['buckets'][$i] += $seconds <= (float) $limit ? 1 : 0;
            }
            $series['sum'] += $seconds;
            $series['count']++;
            $data['requests'][$labels] = $series;

            return $data;
        });
    }

    public function dependency(string $name, bool $up): void
    {
        $this->update(static function (array $data) use ($name, $up): array {
            $data['dependencies'][$name] = (int) $up;

            return $data;
        });
    }

    public function render(): string
    {
        $data = $this->update(static fn (array $data): array => $data);
        $out = "# HELP nexusflow_request_duration_seconds Duration of the requests handled by the service.\n"
            . "# TYPE nexusflow_request_duration_seconds histogram\n";
        foreach ($data['requests'] ?? [] as $labels => $series) {
            foreach (self::BUCKETS as $i => $limit) {
                $out .= "nexusflow_request_duration_seconds_bucket{{$labels},le=\"$limit\"} {$series['buckets'][$i]}\n";
            }
            $out .= "nexusflow_request_duration_seconds_bucket{{$labels},le=\"+Inf\"} {$series['count']}\n"
                . "nexusflow_request_duration_seconds_sum{{$labels}} {$series['sum']}\n"
                . "nexusflow_request_duration_seconds_count{{$labels}} {$series['count']}\n";
        }
        $out .= "# HELP nexusflow_dependency_up 1 if the dependency answers, 0 otherwise.\n"
            . "# TYPE nexusflow_dependency_up gauge\n";
        foreach ($data['dependencies'] ?? [] as $name => $up) {
            $out .= "nexusflow_dependency_up{dependency=\"$name\"} $up\n";
        }

        return $out;
    }

    /** Lit, modifie et réécrit le fichier sans qu'une autre requête s'intercale. */
    private function update(callable $change): array
    {
        $handle = fopen($this->file, 'c+');
        flock($handle, LOCK_EX);
        $data = $change(json_decode(stream_get_contents($handle) ?: '[]', true) ?? []);
        rewind($handle);
        ftruncate($handle, 0);
        fwrite($handle, json_encode($data, JSON_UNESCAPED_SLASHES | JSON_THROW_ON_ERROR));
        fclose($handle); // rend aussi le verrou

        return $data;
    }
}
