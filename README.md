<div align="center">
  <img src="frontend/public/favicon.svg" width="80" alt="NexusFlow" />
  <h1>NexusFlow</h1>
  <p><strong>Architecture Microservices Distribuée</strong> — Polyglotte · gRPC · Redis · Docker</p>

  <a href="#-architecture"><img src="https://img.shields.io/badge/Architecture-gRPC%20%2F%20REST%20%2F%20Redis-06B6D4?style=for-the-badge&labelColor=0a0a1a" /></a>
  <a href="#-stack"><img src="https://img.shields.io/badge/Stack-Go%20%2F%20Python%20%2F%20PHP%20%2F%20React-4f46e5?style=for-the-badge&labelColor=0a0a1a" /></a>
  <a href="#-quick-start"><img src="https://img.shields.io/badge/Docker%20Compose-1%20cmd-22c55e?style=for-the-badge&labelColor=0a0a1a" /></a>
  <a href="https://github.com/MikeCHOKKI"><img src="https://img.shields.io/badge/By%20MikeCHOKKI-0a0a1a?style=for-the-badge&logo=github&logoColor=white" /></a>

  <br/><br/>
  <img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=12,20,24&height=160&section=header&text=NexusFlow&fontSize=48&fontColor=ffffff&fontAlignY=35&desc=Distributed%20Microservice%20Architecture%20%E2%80%94%20Polyglot%20%E2%80%A2%20gRPC%20%E2%80%A2%20Event-Driven&descAlignY=55&descSize=14&animation=fadeIn" />
</div>

---

## 🎯 Vision

**NexusFlow** est une architecture microservices distribuée complète, conçue pour démontrer les principes fondamentaux de la **modularité**, de la **communication inter-services** et de la **résilience** dans un environnement polyglotte.

> 6 services · 4 langages · 2 protocoles de communication · 1 commande pour lancer

Chaque service est autonome, dockerisé, et communique via des protocoles légers :
- **gRPC** pour les appels synchrones (performants, typés, bidirectionnels)
- **Redis Pub/Sub** pour les événements asynchrones (découplage, scalabilité)
- **REST** pour l'API externe (point d'entrée unique)

---

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        🌐 Frontend                              │
│                  React + Tailwind                               │
│                        :5173 / :3000                            │
└──────────────────────────┬──────────────────────────────────────┘
                           │ HTTP REST
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│                     🚪 API Gateway (Go)                         │
│              :8080 — JWT · Rate Limiting · Router               │
│                                                                 │
│  ┌─────────┬──────────┬──────────┬──────────┐                  │
│  │  Auth   │ Catalog  │  Order   │ Payment  │                  │
│  └────┬────┴────┬─────┴────┬─────┴────┬─────┘                  │
└───────┼─────────┼──────────┼──────────┼─────────────────────────┘
        │ gRPC    │ gRPC     │ gRPC     │ gRPC
        ▼         ▼          ▼          ▼
┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐
│   👤     │ │  📦     │ │  📋     │ │  💳     │
│  User    │ │ Catalog  │ │  Order   │ │ Payment  │
│ Service  │ │ Service  │ │  Service │ │ Service  │
│  (Go)    │ │ (Python) │ │  (PHP)   │ │  (Go)    │
│ :50051   │ │ :50052   │ │ :50053   │ │ :50054   │
└────┬─────┘ └──────────┘ └────┬─────┘ └──────────┘
     │                         │
     │              ┌──────────┤
     │              │ Redis    │ (Pub/Sub)
     │              ▼          ▼
     │         ┌──────────────────┐
     │         │   🔔 Notify      │
     │         │   Service        │
     │         │   (Python)       │
     │         │   :50055         │
     │         └────────┬─────────┘
     │                  │ SMTP
     │                  ▼
     │            ┌──────────┐
     │            │  MailHog │
     │            │  :8025   │
     │            └──────────┘
     │
     ├──────────────────────────────────┐
     │            PostgreSQL :5432      │
     │  ┌────────┐ ┌────────┐ ┌──────┐ │
     │  │ users  │ │catalog │ │orders│ │
     │  │ schema │ │ schema │ │schema│ │
     │  └────────┘ └────────┘ └──────┘ │
     │  ┌────────┐                     │
     │  │payments│                     │
     │  │ schema │                     │
     │  └────────┘                     │
     └──────────────────────────────────┘
```

### Flux de communication

| Type | Technologie | Cas d'usage | Latence |
|------|------------|-------------|---------|
| **Sync** | gRPC (HTTP/2) | User→Auth, Order→Payment | <5ms |
| **Async** | Redis Pub/Sub | Order→Notify | <1ms |
| **REST** | HTTP/1.1 | Frontend→Gateway | <10ms |
| **Cache** | Redis | Produits, Sessions | <1ms |

---

## 🧩 Services

| Service | Langage | Port | Protocole | Rôle |
|---------|---------|------|-----------|------|
| **API Gateway** | Go | `:8080` | REST → gRPC | Point d'entrée, auth JWT, routage, événements Redis |
| **User Service** | Go | `:50051` | gRPC | Auth, CRUD utilisateurs, JWT |
| **Catalog Service** | Python | `:50052` | gRPC | Gestion produits, catégories, stock |
| **Order Service** | PHP | `:50053` | HTTP + Redis Pub | Commandes, workflow, événements Redis |
| **Payment Service** | Go | `:50054` | gRPC | Paiements simulés, enregistrés dans PostgreSQL |
| **Notification** | Python | `:50055` | Redis Sub | Emails HTML via MailHog |
| **Frontend** | React/TS | `:3000` | HTTP REST | Dashboard admin, visualisation temps réel |

---

## 🛠️ Stack

<table>
<tr>
<td width="33%" valign="top"><strong>Backend</strong><br/>
Go 1.22 · Python 3.12 · PHP 8.2<br/><br/>
<strong>Frameworks</strong><br/>
FastAPI · Gorilla Mux · pgx/v5
</td>
<td width="33%" valign="top"><strong>Frontend</strong><br/>
React 19 · TypeScript 5.6 · Vite 6<br/>
Tailwind CSS v4 · Phosphor Icons
</td>
<td width="33%" valign="top"><strong>Infra</strong><br/>
Docker · Docker Compose<br/>
PostgreSQL 16 · Redis 7<br/>
MailHog · gRPC · Protobuf
</td>
</tr>
</table>

### Dépendances clés

| Service | Dépendances | Gestion |
|---------|------------|---------|
| Go (gateway, user, payment) | `go-redis`, `pgx`, `jwt-go`, `grpc` | `go.mod` / `go.sum` |
| Python (catalog, notify) | `fastapi`, `asyncpg`, `grpcio`, `aiosmtplib` | `requirements.txt` |
| PHP (order) | `predis/predis` | `composer.json` |
| Frontend | `react`, `tailwindcss`, `phosphor-icons` | `package.json` |

---

## 🚀 Quick Start

### Prérequis
- Docker & Docker Compose v2
- Git
- Make (optionnel)

### Lancer tout le projet

```bash
# Cloner
git clone https://github.com/MikeCHOKKI/nexusflow.git
cd nexusflow

# Démarrer tous les services, charger les données d'exemple et vérifier que tout répond
make demo
# sans make : docker compose up --build -d, puis ./scripts/smoke.sh

# Vérifier l'état
docker compose ps
make ps
```

### Accès

| Service | URL |
|---------|-----|
| **Dashboard Frontend** | [http://localhost:3000](http://localhost:3000) |
| **API Gateway** | [http://localhost:8080](http://localhost:8080) |
| **Health Check** | [http://localhost:8080/health](http://localhost:8080/health) |
| **MailHog (UI)** | [http://localhost:8026](http://localhost:8026) |
| **Prometheus** | [http://localhost:9091](http://localhost:9091) |
| **PostgreSQL** | `localhost:5433` (nexusflow/nexusflow_dev) |
| **Redis** | `localhost:6380` |

### Arrêter

```bash
make down
# Tout remettre à zéro, base de données comprise
make clean
```

PostgreSQL, Redis, MailHog et Prometheus ne sont joignables que depuis ta machine, et les services internes n'ont aucun port
ouvert : tout passe par la passerelle.

### Seed Credentials

| Rôle | Email | Mot de passe |
|------|-------|-------------|
| **Admin** | `admin@nexusflow.local` | `password123` |
| **Client** | `alice@example.com` | `password123` |

Un client ne voit que ses commandes et ses paiements. La gestion des produits, des utilisateurs, des statuts et des
remboursements est réservée à l'administrateur ([ADR 003](docs/adr/003-droits-prix-et-stock.md)).

### API Endpoints

```bash
# ── Auth ─────────────────────────────────────────
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@nexusflow.local", "password": "password123"}' \
  | python3 -c "import json,sys; print(json.load(sys.stdin)['data']['token'])")

# ── Produits ────────────────────────────────────
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/products

# ── Commandes ────────────────────────────────────
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/orders

# ── Dashboard Stats ──────────────────────────────
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/dashboard/stats

# ── Paiements (le montant est celui de la commande) ────────────────────────────────────
curl -X POST http://localhost:8080/api/v1/payments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"order_id":"<order-uuid>","method":"WAVE"}'

# ── Utilisateurs ─────────────────────────────────
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/users

# ── Santé des services ───────────────────────────
curl http://localhost:8080/health
```

---

## 📊 Dashboard

L'interface demande de se connecter, et le menu suit le rôle du compte. Elle n'affiche que ce que les services
répondent : un chiffre manquant est dit « Indisponible », et un refus du serveur reste à l'écran
([ADR 005](docs/adr/005-interface-honnete.md)).

| Page | Administrateur | Client |
|------|----------------|--------|
| **Tableau de bord** | Argent encaissé, totaux, commandes des 7 derniers jours, état réel des services | |
| **Produits** | Recherche, filtre, ajout, modification, suppression | Consultation |
| **Commandes** | Toutes les commandes, changement de statut, annulation | Les siennes |
| **Paiements** | Tous les paiements, remboursement | Les siens |
| **Utilisateurs** | Liste, activation et désactivation | |

---

## 🔎 Suivre et surveiller

Chaque demande reçoit un identifiant, rendu dans l'en-tête `X-Request-ID` et affiché à l'écran en cas de panne. Il se
retrouve dans les journaux de tous les services traversés ([ADR 006](docs/adr/006-journaux-mesures-et-etat.md)) :

```bash
make trace ID=498fbf3d26201b69
```

| Question | Réponse |
|----------|---------|
| Quel service est en panne ? | Tableau de bord, `docker compose ps` ou [`/health`](http://localhost:8080/health) |
| Que lui manque-t-il ? | Tableau de bord, ou `nexusflow_dependency_up == 0` dans [Prometheus](http://localhost:9091) |
| Quelles demandes échouent ? | `sum by (service, operation, code) (increase(nexusflow_request_duration_seconds_count[5m]))` |
| Des e-mails sont-ils perdus ? | `nexusflow_emails_total{result="failed"}` |

---

## 📁 Structure du projet

```
nexusflow/
├── api-gateway/           # Go — Point d'entrée REST → gRPC
├── service-user/          # Go — Auth & utilisateurs
├── service-catalog/       # Python/FastAPI — Produits & catalogue
├── service-order/         # PHP — Commandes & workflow
├── service-payment/       # Go — Paiements (stub)
├── service-notify/        # Python — Notifications emails
├── frontend/              # React + Tailwind — Dashboard
├── protos/                # Définitions Protobuf partagées
├── shared/                # Journaux, mesures et contrôle d'état communs (Go, Python)
├── monitoring/            # Configuration de Prometheus
├── scripts/               # Vérifications sur une pile démarrée
├── db/                    # Migrations SQL + seeds
│   ├── migrations/
│   └── seeds/
├── docs/                  # Documentation & ADRs
│   ├── architecture.md
│   └── adr/
├── docker-compose.yml     # Orchestration complète
├── Makefile               # Commandes automatisées
├── .env.example           # Réglages facultatifs, à copier en .env
└── README.md              # Ce fichier
```

---

## 🔄 Patterns implémentés

| Pattern | Implémentation |
|---------|---------------|
| **API Gateway** | Point d'entrée unique, routage, auth déléguée |
| **Service Registry** | Adresses statiques via docker-compose + env vars |
| **Saga (future)** | Workflow distribué via Redis Pub/Sub |
| **CQRS** | Lectures/écritures séparées (Redis cache + PG writes) |
| **Event-Driven** | Notifications asynchrones via Redis Pub/Sub |
| **Polyglot Persistence** | PostgreSQL (schémas isolés) + Redis (cache/messaging) |
| **Health Check** | Chaque service interroge ses dépendances, la passerelle rassemble |
| **Correlation ID** | Un identifiant par demande, de l'écran aux e-mails |
| **Graceful Shutdown** | Capture SIGINT/SIGTERM dans tous les services |

---

## 🧪 Tests

```bash
# Lancer tous les tests (dans Docker, rien d'autre à installer)
make test

# Tester un seul service
make test-service-user

# Vérifier la sécurité et les paiements de l'extérieur, sur une pile démarrée
make e2e

# Couper puis relancer Redis, et vérifier que NexusFlow tient et se rétablit
make outage

# Provoquer de vraies pannes, et comparer l'état annoncé à la réalité
make monitoring

# Vérifier qu'une commande se suit dans les journaux, sans donnée personnelle
make logs-check

# Vérifier le format du code Go
make lint

# Régénérer le code gRPC après une modification des fichiers .proto
make proto
```

---

## 🛣️ Roadmap

- [ ] **Kubernetes manifests** — Déploiement sur cluster K8s
- [ ] **Service Mesh** — Istio/Linkerd
- [ ] **Alertes et tableaux de bord** — À partir des mesures de Prometheus
- [ ] **Saga Pattern** — Transactions distribuées complètes
- [ ] **CI/CD** — GitHub Actions → build → test → deploy
- [ ] **Rate Limiting avancé** — Par user, par endpoint
- [ ] **Circuit Breaker** — Résilience inter-services

---

## 📄 Licence

[MIT](LICENSE) — fait avec OpenCode par [Mike E.S. Chokki](https://github.com/MikeCHOKKI)

<p align="center">
  <sub>Construisons des solutions qui comptent pour l'Afrique 🌍</sub>
</p>
