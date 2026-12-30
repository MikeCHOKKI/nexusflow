#!/usr/bin/env bash
# Cherche les failles connues dans les bibliothèques des quatre langages, dans
# Docker. Pour Go, seules comptent les failles que le code peut atteindre.
# Interroge des bases publiques : le résultat change avec le temps.
set -uo pipefail
cd "$(dirname "$0")/.."

out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT

run() { # run <nom> <image> <commande sh>
  docker run --rm -v "$PWD":/src:ro -w /src "$2" sh -c "$3" >"$out/$1" 2>&1
  echo $? >"$out/$1.code"
}

run Go golang:1.27-alpine '
  go install golang.org/x/vuln/cmd/govulncheck@latest || exit 1
  code=0
  for service in api-gateway service-user service-payment; do
    echo "— $service"; (cd $service && govulncheck ./...) || code=1
  done
  exit $code' &
run Python python:3.12-slim '
  pip install -q --root-user-action=ignore pip-audit || exit 1
  code=0
  for service in service-catalog service-notify; do
    echo "— $service"; pip-audit --progress-spinner off -r $service/requirements.txt || code=1
  done
  exit $code' &
run PHP composer:2 'cd service-order && composer audit --locked --no-interaction' &
run Interface node:26-alpine 'cd frontend && npm audit --no-update-notifier' &
wait

failures=0
for name in Go Python PHP Interface; do
  if [ "$(cat "$out/$name.code")" = 0 ]; then
    echo "✓ $name : aucune faille connue"
  else
    failures=$((failures + 1))
    echo "✗ $name"
    cat "$out/$name"
  fi
done
exit "$((failures > 0))"
