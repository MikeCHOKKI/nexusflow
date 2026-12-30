<?php

declare(strict_types=1);

namespace NexusFlow;

/**
 * Journaux du service, avec les mêmes champs que les services Go et Python.
 *
 * PHP repart de zéro à chaque requête : l'état statique ne concerne donc jamais
 * qu'une seule requête.
 */
final class Telemetry
{
    private const SERVICE = 'service-order';

    private static string $requestId = '';

    /** Suit la requête en cours : identifiant reçu, erreurs PHP, ligne finale et mesure. */
    public static function observe(string $method, string $path, string $requestId): void
    {
        self::$requestId = $requestId;
        $start = microtime(true);

        // Les erreurs vont dans les journaux, jamais dans la réponse.
        ini_set('display_errors', '0');
        set_error_handler(static function (int $level, string $message, string $file, int $line): bool {
            if (error_reporting() & $level) {
                self::log('WARN', $message, ['at' => basename($file) . ':' . $line]);
            }

            return true;
        });

        // À l'arrêt du script, car json_response() termine l'exécution.
        register_shutdown_function(static function () use ($method, $path, $start): void {
            $fatal = error_get_last();
            if ($fatal !== null && ($fatal['type'] & (E_ERROR | E_PARSE | E_CORE_ERROR | E_COMPILE_ERROR))) {
                self::log('ERROR', 'fatal error', ['error' => strtok($fatal['message'], "\n")]);
            }
            $code = (int) http_response_code();
            $seconds = microtime(true) - $start;
            $operation = self::operation($method, $path);
            self::log($code >= 500 ? 'ERROR' : 'INFO', 'request', [
                'operation'   => $operation,
                'code'        => (string) $code,
                'duration_ms' => (int) ($seconds * 1000),
            ]);
            (new Metrics())->request($operation, (string) $code, $seconds);
        });
    }

    public static function requestId(): string
    {
        return self::$requestId;
    }

    /** @param array<string, mixed> $fields */
    public static function log(string $level, string $message, array $fields = []): void
    {
        file_put_contents('php://stderr', self::line($level, $message, $fields) . "\n");
    }

    /**
     * Décrit une erreur sans sa trace : PHP y écrit les arguments des fonctions,
     * donc l'e-mail et l'adresse du client.
     *
     * @return array{error: string, at: string}
     */
    public static function describe(\Throwable $e): array
    {
        return [
            'error' => $e::class . ': ' . $e->getMessage(),
            'at'    => basename($e->getFile()) . ':' . $e->getLine(),
        ];
    }

    /** @param array<string, mixed> $fields */
    public static function line(string $level, string $message, array $fields = []): string
    {
        $now = new \DateTimeImmutable('now', new \DateTimeZone('UTC'));
        $entry = ['time' => $now->format('Y-m-d\TH:i:s.u\Z'), 'level' => $level, 'msg' => $message, 'service' => self::SERVICE]
            + $fields
            + (self::$requestId === '' ? [] : ['request_id' => self::$requestId]);

        return json_encode($entry, JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES | JSON_INVALID_UTF8_SUBSTITUTE) ?: '{}';
    }

    /** « GET /orders/{id} » pour n'importe quelle commande. */
    public static function operation(string $method, string $path): string
    {
        return $method . ' ' . preg_replace('#[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}#i', '{id}', $path);
    }
}
