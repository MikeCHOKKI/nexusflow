#!/usr/bin/env bash
# Vérifie que NexusFlow dit la vérité sur son état : on coupe Redis, PostgreSQL,
# le serveur d'e-mails puis un service, et on compare ce qu'il annonce à ce qui
# manque vraiment. Vérifie ensuite que Prometheus en a gardé la trace.
set -uo pipefail
cd "$(dirname "$0")/.."
. scripts/lib.sh

PROMETHEUS="http://localhost:${PROMETHEUS_PORT:-9091}/api/v1/query"

trap 'docker compose start redis postgres mailhog service-user >/dev/null 2>&1' EXIT

# announced <état attendu : gateway user catalog order payment notify>
# Laisse 20 s à l'état pour changer, puis compare service par service.
announced() {
  local expected="$*" got=""
  for _ in $(seq 1 20); do
    BODY=$(curl -s --max-time 10 "$API/health")
    got="$(field api-gateway) $(field service-user) $(field service-catalog) $(field service-order) $(field service-payment) $(field service-notify)"
    [ "$got" = "$expected" ] && break
    sleep 1
  done
  [ "$got" = "$expected" ]
  report $? "passerelle, comptes, catalogue, commandes, paiements, e-mails : $got"
}

# measured <texte> <requête PromQL> <valeur attendue>
measured() {
  local got
  got=$(curl -sG "$PROMETHEUS" --data-urlencode "query=$2" | sed -n 's/.*"value":\[[^,]*,"\([^"]*\)".*/\1/p')
  [ "$got" = "$3" ]
  report $? "$1 : ${got:-aucune mesure}"
}

wait_for_quota

echo "→ Tout fonctionne"
announced up up up up up up
check "Connexion" 200 POST /auth/login "$LOGIN"
TOKEN=$(field token)
check "Commande" 201 POST /orders "$ORDER"
check "Paiement" 200 POST /payments "{\"order_id\":\"$(first_id)\",\"method\":\"WAVE\"}"

echo "→ Redis coupé : l'API continue, les e-mails sont arrêtés"
docker compose stop redis >/dev/null 2>&1
announced degraded degraded degraded degraded up down
sleep 6 # une lecture de Prometheus au moins
docker compose start redis >/dev/null 2>&1

echo "→ Serveur d'e-mails coupé"
docker compose stop mailhog >/dev/null 2>&1
announced up up up up up down
docker compose start mailhog >/dev/null 2>&1

echo "→ PostgreSQL coupé"
docker compose stop postgres >/dev/null 2>&1
announced up down down down down up
docker compose start postgres >/dev/null 2>&1

echo "→ Service des comptes arrêté"
docker compose stop service-user >/dev/null 2>&1
announced up down up up up up
docker compose start service-user >/dev/null 2>&1

echo "→ Tout est revenu"
announced up up up up up up
sleep 6

echo "→ Prometheus s'en souvient"
measured "Services lus" 'sum(up{job="nexusflow"})' 6
measured "Services qui ont vu Redis coupé" 'count(min_over_time(nexusflow_dependency_up{dependency="redis"}[3m]) == 0)' 5
# Sur 3 minutes : un service redémarré recompte à partir de zéro.
measured "Services qui ont compté la commande payée" 'count(count by (service) (count_over_time(nexusflow_request_duration_seconds_count[3m])))' 6

echo "→ Les mesures ne sont pas publiques"
[ "$(curl -s -o /dev/null -w '%{http_code}' "http://localhost:${GATEWAY_PORT:-8080}/metrics")" = 404 ]
report $? "/metrics absent du port ouvert aux clients"

finish "NexusFlow annonce son état réel"
