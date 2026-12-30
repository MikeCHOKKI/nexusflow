# ─── Order Service ───────────────────────────────────────────
FROM php:8.5-cli AS base

RUN apt-get update && apt-get install -y --no-install-recommends \
        libpq-dev unzip git && \
    docker-php-ext-install pdo_pgsql && \
    rm -rf /var/lib/apt/lists/*

COPY --from=composer:2 /usr/bin/composer /usr/bin/composer
WORKDIR /app

COPY service-order/composer.json service-order/composer.lock ./
RUN composer install --no-autoloader --no-scripts --no-dev

COPY service-order/ ./

# Tests : docker build --target test (étape ignorée par les builds normaux)
FROM base AS test
RUN composer install --no-scripts
RUN vendor/bin/phpunit

FROM base
RUN composer dump-autoload --optimize --no-dev
EXPOSE 50053
# Le serveur de PHP ne sait s'arrêter que sur SIGINT
STOPSIGNAL SIGINT
# -q : sans les lignes d'accès de PHP, qui ne sont pas en JSON
CMD ["php", "-q", "-S", "0.0.0.0:50053", "server.php"]
