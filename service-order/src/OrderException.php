<?php

declare(strict_types=1);

namespace NexusFlow;

/** Refus attendu d'une demande : le message et le code HTTP vont au client. */
final class OrderException extends \RuntimeException
{
    public function __construct(string $message, public readonly int $httpStatus)
    {
        parent::__construct($message);
    }
}
