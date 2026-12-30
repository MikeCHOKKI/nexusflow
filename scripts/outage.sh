#!/usr/bin/env bash
# Vérifie qu'une pile démarrée supporte une panne : les paiements survivent au
# redémarrage de leur service, l'API répond vite sans Redis, puis les e-mails
# repartent seuls, et chaque service s'arrête proprement. Va au bout même en cas d'échec, puis sort en erreur.
set -uo pipefail
cd "$(dirname "$0")/.."
. scripts/lib.sh

MAIL="http://localhost:${MAILHOG_PORT:-8026}/api/v2/search?kind=containing&query="

trap 'docker compose start >/dev/null 2>&1' EXIT

wait_for_quota

echo "→ Redémarrage du service de paiement"
check "Connexion" 200 POST /auth/login "$LOGIN"
TOKEN=$(field token)
check "Commande" 201 POST /orders "$ORDER"
check "Paiement" 200 POST /payments "{\"order_id\":\"$(first_id)\",\"method\":\"WAVE\"}"
payment=$(first_id)
docker compose restart service-payment >/dev/null 2>&1
sleep 3
check "Paiement relu après redémarrage" 200 GET "/payments/$payment"

echo "→ Redis coupé"
docker compose stop redis >/dev/null 2>&1
check "Connexion" 200 POST /auth/login "$LOGIN"
check "Liste des produits" 200 GET /products
check "Fiche produit" 200 GET "/products/$PRODUCT"
check "Commande" 201 POST /orders "$ORDER"
check "Paiement" 200 POST /payments "{\"order_id\":\"$(first_id)\",\"method\":\"WAVE\"}"

echo "→ Redis relancé"
docker compose start redis >/dev/null 2>&1
sleep 8
check "Commande" 201 POST /orders "$ORDER"
order=$(first_id)
sent=1
for _ in $(seq 1 10); do
  if [ -n "$order" ] && curl -s "$MAIL$order" | grep -q "\"total\":[1-9]"; then sent=0; break; fi
  sleep 1
done
report $sent "E-mail de confirmation reçu"

# Un service qui ignore la demande d'arrêt est tué après 10 s (code 137), au
# milieu de ce qu'il faisait.
echo "→ Arrêt de chaque service"
services="api-gateway service-user service-payment service-catalog service-notify service-order"
# shellcheck disable=SC2086
docker compose stop $services >/dev/null 2>&1
for service in $services; do
  code=$(docker inspect -f '{{.State.ExitCode}}' "$(docker compose ps -aq "$service")")
  [ "$code" = 0 ]
  report $? "Arrêt propre de $service : code $code"
done

finish "NexusFlow supporte la panne et se rétablit seul"
