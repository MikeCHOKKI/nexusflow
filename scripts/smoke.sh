#!/usr/bin/env bash
# Vérifie qu'une pile démarrée fonctionne de bout en bout : données d'exemple,
# connexion, lecture du catalogue. S'arrête à la première erreur.
set -euo pipefail
cd "$(dirname "$0")/.."

API="http://localhost:${GATEWAY_PORT:-8080}/api/v1"
TOKEN=""

# Réessaie : les services peuvent mettre plusieurs secondes à répondre au démarrage.
retry() {
  for _ in $(seq 1 30); do
    if "$@"; then return 0; fi
    sleep 2
  done
  echo "ÉCHEC après 30 essais : $*" >&2
  return 1
}

seed() {
  docker compose exec -T postgres sh -c \
    'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f /db/seeds/seed.sql' >/dev/null 2>&1
}

login() {
  TOKEN=$(curl -fsS --max-time 10 -X POST "$API/auth/login" -H 'Content-Type: application/json' \
    -d "{\"email\":\"$1\",\"password\":\"password123\"}" 2>/dev/null |
    sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
  test -n "$TOKEN"
}

has_product() {
  curl -fsS --max-time 10 "$API/products?limit=100" -H "Authorization: Bearer $TOKEN" 2>/dev/null |
    grep -q 'Smartphone Pro X'
}

echo "→ Données d'exemple"
retry seed
for email in admin@nexusflow.local alice@example.com; do
  echo "→ Connexion de $email"
  retry login "$email"
done
echo "→ Lecture du catalogue"
retry has_product
echo "✓ NexusFlow répond : http://localhost:${FRONTEND_PORT:-3000}"
