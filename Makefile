SERVICES := api-gateway service-user service-payment service-catalog service-notify service-order

.PHONY: help up down build proto migrate seed demo test smoke e2e monitoring logs-check outage audit lint logs trace ps restart clean

help: ## Affiche cette aide
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
	awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

up: ## Démarre tous les services
	docker compose up --build -d

down: ## Arrête tous les services
	docker compose down

clean: ## Remet à zéro : supprime conteneurs, images et BASE DE DONNÉES de NexusFlow
	docker compose down --volumes --rmi local --remove-orphans

build: ## Construit toutes les images
	docker compose build

proto: ## Régénère le code Go partagé depuis les fichiers .proto
	docker build -f protos/Dockerfile --output type=local,dest=protos/gen/go/nexusflow .

migrate: ## Rejoue les migrations de la base (fait aussi par make up)
	docker compose run --rm migrate

seed: ## Charge les données d'exemple (sans doublon si relancé)
	docker compose exec -T postgres sh -c 'psql -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$$POSTGRES_DB" -f /db/seeds/seed.sql'

demo: up smoke ## Démarre tout, charge les données d'exemple et vérifie la pile

test: $(addprefix test-,$(SERVICES) frontend) ## Lance tous les tests, dans Docker

test-%:
	docker build --progress=plain --target test -f $*/Dockerfile .

smoke: ## Charge les données d'exemple et vérifie une pile déjà démarrée
	./scripts/smoke.sh

e2e: ## Vérifie la sécurité et les paiements sur une pile déjà démarrée
	docker run --rm --network host -e API="http://localhost:$${GATEWAY_PORT:-8080}" \
		-v "$(CURDIR)/tests/e2e":/e2e:ro python:3.12-slim python -m unittest discover -v -s /e2e

monitoring: ## Vérifie l'état et les mesures des services en provoquant de vraies pannes
	./scripts/monitoring.sh

logs-check: ## Vérifie qu'une commande se suit dans les journaux, sans donnée personnelle
	./scripts/logs.sh

outage: ## Coupe puis relance Redis et vérifie que NexusFlow tient et se rétablit
	./scripts/outage.sh

audit: ## Cherche les failles connues dans les bibliothèques des quatre langages
	./scripts/audit.sh

lint: ## Vérifie le format du code Go
	@out=$$(docker run --rm -v "$(CURDIR)":/src:ro -w /src golang:1.27-alpine gofmt -l api-gateway service-user service-payment shared/go); \
	test -z "$$out" || (echo "À formater :"; echo "$$out"; exit 1)

logs: ## Suit les journaux de tous les services
	docker compose logs -f

trace: ## Suit une requête dans tous les services : make trace ID=<X-Request-ID>
	@test -n "$(ID)" || (echo "Usage : make trace ID=<identifiant>"; exit 1)
	@docker compose logs --no-log-prefix --no-color | grep -F '"$(ID)"' | sort

ps: ## Liste les conteneurs
	docker compose ps

restart: down up ## Redémarre tous les services
