#!/usr/bin/env bash
# Vérifie les journaux d'une pile démarrée : une commande et son paiement se
# suivent d'un service à l'autre avec un seul identifiant, chaque ligne est en
# JSON et aucune ne contient d'adresse e-mail, de mot de passe ou de jeton.
set -uo pipefail
cd "$(dirname "$0")/.."
. scripts/lib.sh

SERVICES="api-gateway service-user service-catalog service-order service-payment service-notify"
LOGS=$(mktemp -d)
trap 'rm -rf "$LOGS"' EXIT

collect() {
  for service in $SERVICES; do
    docker compose logs --no-log-prefix --no-color "$service" >"$LOGS/$service"
  done
}

followed() { # followed <nom> <identifiant> <services...> : chacun a écrit l'identifiant
  local name=$1 id=$2 service ok
  shift 2
  for service in "$@"; do
    [ -n "$id" ] && grep -q "\"request_id\":\"$id\"" "$LOGS/$service"
    ok=$?
    report $ok "$name : suivi dans $service"
  done
}

absent() { # absent <texte> <motif> : aucune ligne ne correspond
  local count
  count=$(cat "$LOGS"/* | grep -cE "$2")
  [ "$count" -eq 0 ]
  report $? "$1 : $count ligne(s)"
}

wait_for_quota

echo "→ Une commande payée"
check "Connexion" 200 POST /auth/login "$LOGIN"
TOKEN=$(field token)
check "Commande" 201 POST /orders "$ORDER"
order_request=$REQUEST_ID
check "Paiement" 200 POST /payments "{\"order_id\":\"$(first_id)\",\"method\":\"WAVE\"}"
payment_request=$REQUEST_ID
sleep 2 # le temps d'envoyer les e-mails
collect

echo "→ Le même identifiant partout"
followed "Commande" "$order_request" api-gateway service-user service-order service-catalog service-notify
followed "Paiement" "$payment_request" api-gateway service-user service-order service-payment service-notify

echo "→ Des journaux lisibles par un programme, sans donnée personnelle"
for service in $SERVICES; do
  # Seule exception : la ligne écrite par PHP lui-même au démarrage.
  other=$(grep -v 'PHP .* Development Server' "$LOGS/$service" | grep -cvE '^\{"time":".*"level":".*"service":"'"$service"'".*\}$')
  [ "$other" -eq 0 ]
  report $? "$service : $other ligne(s) hors format JSON"
done
absent "Adresse e-mail" '[[:alnum:]._+-]+@[[:alnum:]-]+\.[[:alnum:].]+'
absent "Mot de passe ou jeton" 'password123|nexusflow_dev|eyJ[[:alnum:]_-]{10,}\.'

finish "Une commande se suit d'un bout à l'autre dans les journaux"
