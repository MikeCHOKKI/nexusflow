#!/usr/bin/env bash
# Vérifie qu'une pile démarrée supporte une panne : les paiements survivent au
# redémarrage de leur service, l'API répond vite sans Redis, puis les e-mails
# repartent seuls. Va au bout même en cas d'échec, puis sort en erreur.
set -uo pipefail
cd "$(dirname "$0")/.."

API="http://localhost:${GATEWAY_PORT:-8080}/api/v1"
MAIL="http://localhost:${MAILHOG_PORT:-8026}/api/v2/search?kind=containing&query="
PRODUCT="b0000000-0000-0000-0000-000000000003"
MAX_SECONDS=3
TOKEN=""
BODY=""
failures=0

trap 'docker compose start redis >/dev/null 2>&1' EXIT

report() { # report <0 si réussi> <texte>
  if [ "$1" -eq 0 ]; then echo "✓ $2"; else echo "✗ $2"; failures=$((failures + 1)); fi
}

# check <nom> <code attendu> <méthode> <chemin> [corps] : la réponse est gardée dans BODY.
check() {
  local out code seconds
  out=$(curl -s --max-time 15 -w '\n%{http_code} %{time_total}' -X "$3" "$API$4" \
    -H 'Content-Type: application/json' -H "Authorization: Bearer $TOKEN" ${5:+-d "$5"})
  BODY=${out%$'\n'*}
  read -r code seconds <<<"${out##*$'\n'}"
  [ "$code" = "$2" ] && awk "BEGIN { exit !($seconds < $MAX_SECONDS) }"
  report $? "$1 : code $code en ${seconds}s"
}

field() { sed -n "s/.*\"$1\":\"\([^\"]*\)\".*/\1/p" <<<"$BODY"; }
order_id() { grep -o '"id":"[^"]*"' <<<"$BODY" | head -1 | cut -d'"' -f4; }

LOGIN='{"email":"admin@nexusflow.local","password":"password123"}'
ORDER="{\"items\":[{\"product_id\":\"$PRODUCT\",\"quantity\":1}],\"shipping_address\":\"Cotonou\"}"

# D'autres tests ont pu épuiser les 100 requêtes par minute : attendre que ça passe.
for _ in $(seq 1 14); do
  [ "$(curl -s -o /dev/null -w '%{http_code}' "$API/health")" = 429 ] || break
  sleep 5
done

echo "→ Redémarrage du service de paiement"
check "Connexion" 200 POST /auth/login "$LOGIN"
TOKEN=$(field token)
check "Commande" 201 POST /orders "$ORDER"
check "Paiement" 200 POST /payments "{\"order_id\":\"$(order_id)\",\"method\":\"WAVE\"}"
payment=$(order_id)
docker compose restart service-payment >/dev/null 2>&1
sleep 3
check "Paiement relu après redémarrage" 200 GET "/payments/$payment"

echo "→ Redis coupé"
docker compose stop redis >/dev/null 2>&1
check "Connexion" 200 POST /auth/login "$LOGIN"
check "Liste des produits" 200 GET /products
check "Fiche produit" 200 GET "/products/$PRODUCT"
check "Commande" 201 POST /orders "$ORDER"
check "Paiement" 200 POST /payments "{\"order_id\":\"$(order_id)\",\"method\":\"WAVE\"}"

echo "→ Redis relancé"
docker compose start redis >/dev/null 2>&1
sleep 8
check "Commande" 201 POST /orders "$ORDER"
order=$(order_id)
sent=1
for _ in $(seq 1 10); do
  if [ -n "$order" ] && curl -s "$MAIL$order" | grep -q "\"total\":[1-9]"; then sent=0; break; fi
  sleep 1
done
report $sent "E-mail de confirmation reçu"

if [ "$failures" -gt 0 ]; then
  echo "ÉCHEC : $failures vérification(s) sur la panne" >&2
  exit 1
fi
echo "✓ NexusFlow supporte la panne et se rétablit seul"
