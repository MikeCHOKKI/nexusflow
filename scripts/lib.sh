# Outils communs aux scripts qui vérifient une pile démarrée. À charger avec « . ».
# shellcheck shell=bash

API="http://localhost:${GATEWAY_PORT:-8080}/api/v1"
PRODUCT="b0000000-0000-0000-0000-000000000003"
LOGIN='{"email":"admin@nexusflow.local","password":"password123"}'
ORDER="{\"items\":[{\"product_id\":\"$PRODUCT\",\"quantity\":1}],\"shipping_address\":\"Cotonou\"}"
MAX_SECONDS=3
TOKEN=""
BODY=""
REQUEST_ID=""
failures=0

report() { # report <0 si réussi> <texte>
  if [ "$1" -eq 0 ]; then echo "✓ $2"; else echo "✗ $2"; failures=$((failures + 1)); fi
}

# check <nom> <code attendu> <méthode> <chemin> [corps]
# La réponse est gardée dans BODY et l'identifiant de la requête dans REQUEST_ID.
check() {
  local out code seconds
  out=$(curl -s --max-time 15 -w '\n%{http_code} %{time_total} %header{x-request-id}' -X "$3" "$API$4" \
    -H 'Content-Type: application/json' -H "Authorization: Bearer $TOKEN" ${5:+-d "$5"})
  BODY=${out%$'\n'*}
  read -r code seconds REQUEST_ID <<<"${out##*$'\n'}"
  [ "$code" = "$2" ] && awk "BEGIN { exit !($seconds < $MAX_SECONDS) }"
  report $? "$1 : code $code en ${seconds}s"
}

field() { sed -n "s/.*\"$1\":\"\([^\"]*\)\".*/\1/p" <<<"$BODY"; }
first_id() { grep -o '"id":"[^"]*"' <<<"$BODY" | head -1 | cut -d'"' -f4; }

# D'autres tests ont pu épuiser les 100 requêtes par minute : attendre que ça passe.
wait_for_quota() {
  for _ in $(seq 1 14); do
    [ "$(curl -s -o /dev/null -w '%{http_code}' "$API/health")" = 429 ] || break
    sleep 5
  done
}

finish() { # finish <texte en cas de succès>
  if [ "$failures" -gt 0 ]; then
    echo "ÉCHEC : $failures vérification(s)" >&2
    exit 1
  fi
  echo "✓ $1"
}
