# Architecture de NexusFlow

Ce document décrit ce que fait le code. Le pourquoi des choix est dans les [fiches de décision](adr/).

## Vue d'ensemble

```mermaid
flowchart TB
    web["Interface<br/>React, nginx"] -->|REST| gw["api-gateway<br/>Go"]

    gw -->|gRPC| user["service-user<br/>Go"]
    gw -->|gRPC| catalog["service-catalog<br/>Python"]
    gw -->|HTTP| order["service-order<br/>PHP"]
    gw -->|gRPC| payment["service-payment<br/>Go"]
    order -->|"HTTP : réserver, rendre"| catalog

    user & catalog & order & payment --> pg[("PostgreSQL<br/>un schéma par service")]

    gw & order -.->|événements| redis(["Redis"])
    redis -.->|événements| notify["service-notify<br/>Python"]
    notify -->|SMTP| mail["MailHog"]
```

Prometheus lit aussi les mesures des six services toutes les quelques secondes. Il n'est pas dessiné, pour garder le schéma
lisible.

| Service | Rôle | Parle | Dépend de |
|---|---|---|---|
| `api-gateway` | Seule entrée : identité, droits, limite de requêtes, assemblage du tableau de bord | REST | Redis (facultatif) |
| `service-user` | Comptes, mots de passe, jetons de connexion | gRPC | PostgreSQL, Redis (facultatif) |
| `service-catalog` | Produits, prix, stock | gRPC et HTTP | PostgreSQL, Redis (facultatif) |
| `service-order` | Commandes et leurs statuts | HTTP | PostgreSQL, catalogue, Redis (facultatif) |
| `service-payment` | Paiements et remboursements, avec un prestataire simulé | gRPC | PostgreSQL |
| `service-notify` | E-mails envoyés à la suite des événements | écoute Redis | Redis, serveur d'e-mails |

Redis a quatre usages : compter les requêtes par adresse, garder la fiche d'un produit cinq minutes, consulter la liste des
jetons révoqués et transporter les événements (canal `nexusflow:notifications`).

## Une commande, du panier à l'e-mail

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant G as api-gateway
    participant U as service-user
    participant O as service-order
    participant S as service-catalog
    participant P as service-payment
    participant R as Redis
    participant N as service-notify

    Note over C,U: Les deux demandes commencent par ce contrôle
    C->>G: demande + jeton
    G->>U: ValidateToken
    U-->>G: identité et rôle

    C->>G: POST /orders (produits, quantités)
    G->>O: POST /orders
    O->>S: réserver les articles
    S-->>O: nom, prix, devise
    O->>O: enregistrer la commande
    O-)R: order.created
    O-->>G: commande « en attente »
    G-->>C: 201
    R-)N: order.created
    N->>N: e-mail de confirmation

    C->>G: POST /payments (commande, moyen)
    G->>O: lire la commande du client
    O-->>G: montant à payer
    G->>P: ProcessPayment
    P->>P: enregistrer, puis appeler le prestataire simulé
    alt accepté (9 fois sur 10)
        P-->>G: completed
        G->>O: lier le paiement, confirmer la commande
        G-)R: payment.received
    else refusé
        P-->>G: failed
        G-)R: payment.failed
    end
    G-->>C: 200, résultat du paiement
    R-)N: reçu ou refus
    N->>N: e-mail au client
```

Le client n'envoie ni prix ni montant. Si l'enregistrement de la commande échoue, les articles réservés sont rendus.

## Données

```mermaid
erDiagram
    USERS ||--o{ ORDERS : "passe"
    ORDERS ||--|{ ORDER_ITEMS : "contient"
    PRODUCTS ||--o{ ORDER_ITEMS : "copié dans"
    ORDERS ||--o{ PAYMENTS : "payée par"

    USERS {
        uuid id PK
        string email UK
        string password "empreinte bcrypt"
        string role "admin ou customer"
        bool is_active
    }
    PRODUCTS {
        uuid id PK
        string name
        decimal price
        string category
        int stock
    }
    ORDERS {
        uuid id PK
        uuid user_id
        decimal total_amount
        enum status
        uuid payment_id
        string customer_email
    }
    ORDER_ITEMS {
        uuid id PK
        uuid order_id FK
        uuid product_id
        string product_name
        int quantity
        decimal unit_price
    }
    PAYMENTS {
        uuid id PK
        uuid order_id
        decimal amount
        enum method
        enum status
        string refund_reason
    }
```

Seules les colonnes utiles à la lecture sont montrées ; le schéma complet est dans [`db/migrations`](../db/migrations).

- **Un schéma par service** (`users`, `catalog`, `orders`, `payments`), et aucun service ne lit celui d'un autre. Une seule
  liaison est donc vérifiée par la base : celle d'une commande et de ses articles. La séparation est une règle du code, car
  tous utilisent le même compte PostgreSQL.
- **Un article garde le nom et le prix du jour de l'achat** : modifier un produit ne change pas les anciennes commandes.
- **Une commande a au plus un paiement en cours ou accepté**, grâce à un index unique. Les refus restent enregistrés.

## Quand quelque chose tombe en panne

| Panne | Ce qui se passe |
|---|---|
| Redis | L'API continue, sans cache, sans limite de requêtes et sans e-mails. Les notifications se réabonnent seules, mais les e-mails émis pendant la coupure sont perdus |
| Un service interne | Les demandes qui en dépendent reçoivent une erreur 503 ou 502 ; les autres continuent |
| Un service trop lent | Attente limitée : 5 s pour un appel gRPC, 8 s pour une commande, 0,3 s pour Redis |
| Un service qui plante | Docker le relance |
| PostgreSQL | Plus personne ne peut se connecter. `/health`, `docker compose ps` et Prometheus disent encore ce qui manque |

`make outage` et `make monitoring` provoquent ces pannes pour de vrai, sauf la lenteur et le plantage. Détails :
[ADR 004](adr/004-paiements-et-pannes.md) et [ADR 006](adr/006-journaux-mesures-et-etat.md).

## Sécurité

- **Identité** : jeton signé valable 24 heures, vérifié à chaque demande par `service-user`, qui refuse aussi les comptes
  désactivés.
- **Droits** : contrôlés par la passerelle ([ADR 003](adr/003-droits-prix-et-stock.md)). Les services internes lui font
  confiance et n'ont donc aucun port ouvert.
- **Limite de requêtes** : 100 par minute et par adresse.
- **Journaux** : ni mot de passe, ni jeton, ni adresse de client ; `make logs-check` le vérifie sur une commande.
