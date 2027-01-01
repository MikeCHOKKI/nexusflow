# NexusFlow

[![Vérifications](https://github.com/MikeCHOKKI/nexusflow/actions/workflows/ci.yml/badge.svg)](https://github.com/MikeCHOKKI/nexusflow/actions/workflows/ci.yml)

Une boutique en ligne découpée en six services écrits en Go, Python et PHP, avec une console d'administration en React.
Les paiements sont simulés. Le sujet du projet n'est pas la boutique, mais ce qui se passe entre les services : qui a le
droit de faire quoi, ce qu'il advient d'un paiement quand un service tombe, et comment retrouver la cause d'une panne.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/captures/tableau-de-bord-sombre.png">
  <img src="docs/captures/tableau-de-bord-clair.png" alt="Tableau de bord : argent encaissé, commandes des sept derniers jours, état des six services et dernières commandes">
</picture>

## Essayer

Il faut Docker avec Compose v2, Git et Make. La première construction prend plusieurs minutes.

```bash
git clone https://github.com/MikeCHOKKI/nexusflow.git
cd nexusflow
make demo    # construit, démarre, charge les données d'exemple et vérifie que tout répond
```

Sans Make : `docker compose up --build -d`, puis `./scripts/smoke.sh`.

| Adresse | Contenu |
|---|---|
| <http://localhost:3000> | La console |
| <http://localhost:8026> | MailHog, qui capte les e-mails envoyés |
| <http://localhost:9091> | Prometheus, pour les mesures |
| <http://localhost:8080/health> | L'état des services |

| Compte d'exemple | Mot de passe | Voit |
|---|---|---|
| `admin@nexusflow.local` | `password123` | Tout |
| `alice@example.com` | `password123` | Le catalogue, ses commandes et ses paiements |

`make down` arrête tout et garde les données. `make clean` supprime aussi la base et les images. Pour changer un port,
copier `.env.example` en `.env`. `make help` liste toutes les commandes.

## Comment c'est fait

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

Seules l'interface et la passerelle sont ouvertes au réseau. Le déroulé d'une commande, les données et le comportement en
panne sont dans [docs/architecture.md](docs/architecture.md).

Les règles qui comptent sont vérifiées de l'extérieur, sur la pile complète :

| Règle | Pourquoi | Fiche |
|---|---|---|
| Le serveur décide du prix, du stock et des droits | Un client pouvait acheter un téléphone de 450 000 FCFA pour 1 FCFA | [ADR 003](docs/adr/003-droits-prix-et-stock.md) |
| Une commande ne se paie qu'une fois | Huit demandes simultanées la faisaient payer sept fois | [ADR 004](docs/adr/004-paiements-et-pannes.md) |
| L'API fonctionne sans Redis | Sa coupure arrêtait toute la boutique | [ADR 004](docs/adr/004-paiements-et-pannes.md) |
| L'interface n'invente aucun chiffre | Elle affichait 48 millions de FCFA de ventes fictives | [ADR 005](docs/adr/005-interface-honnete.md) |
| Une panne se suit d'un service à l'autre | `/health` annonçait que tout allait bien, base coupée comprise | [ADR 006](docs/adr/006-journaux-mesures-et-etat.md) |

## Voir une panne

```bash
docker compose stop redis service-catalog
```

![Tableau de bord pendant la panne : le nombre de produits est indisponible, trois services fonctionnent sans Redis, le catalogue ne répond pas et les notifications sont en panne](docs/captures/panne.png)

Le reste de la console continue de fonctionner. En ouvrant la page des produits, l'administrateur lit « Le service ne
répond pas », avec une référence. Cette référence retrouve la demande dans les journaux de tous les services traversés :

```console
$ make trace ID=5512ba2ab237e017
{"level":"INFO","msg":"request","service":"service-user","operation":"ValidateToken","code":"OK", …}
{"level":"INFO","msg":"request","service":"frontend","path":"/api/v1/products","code":503, …}
{"level":"ERROR","msg":"call failed","service":"api-gateway","to":"service-catalog:50052","code":"Unavailable", …}
```

*(Extrait réel, raccourci.)* Pour tout relancer : `docker compose start`.

## Utiliser l'API

```bash
API=http://localhost:8080/api/v1

TOKEN=$(curl -s $API/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"password123"}' |
  sed 's/.*"token":"\([^"]*\)".*/\1/')

# Commander : le client envoie un produit et une quantité, jamais un prix
curl -s $API/orders -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"items":[{"product_id":"b0000000-0000-0000-0000-000000000003","quantity":1}],"shipping_address":"Cotonou"}'

# Payer, avec l'identifiant de la commande reçue. Environ un paiement sur dix est refusé, exprès
curl -s $API/payments -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"order_id":"<identifiant>","method":"WAVE"}'
```

Les e-mails de confirmation et de reçu arrivent dans MailHog. Toutes les routes, avec leur rôle requis, tiennent dans
[`router.go`](api-gateway/cmd/server/router.go).

## Tests

| Commande | Ce qu'elle vérifie | Pile démarrée |
|---|---|---|
| `make test` | Les tests de chaque service et de l'interface, dans Docker | non |
| `make e2e` | Droits, prix, stock et paiements, de l'extérieur | oui |
| `make monitoring` | L'état annoncé pendant de vraies pannes | oui |
| `make outage` | Redis coupé puis rétabli, arrêt propre de chaque service | oui |
| `make logs-check` | Une commande se suit dans les journaux, sans donnée personnelle | oui |

GitHub les lance toutes à chaque pull request. `make audit` cherche en plus les failles connues dans les bibliothèques, à la
demande : son résultat dépend du jour, pas seulement du code.

## La part de l'IA

La première version, de juin 2026, a été faite avec OpenCode. Depuis décembre 2026, le projet est repris avec Claude
(Anthropic), dans Claude Code.

| Mike E.S. Chokki | Claude |
|---|---|
| Fixe le but et l'ordre des travaux | Audite l'existant et propose un plan |
| Valide le plan avant le premier changement | Écrit le code, les tests, les fiches et ce README |
| Tranche des choix, par exemple les paiements dans PostgreSQL | Propose les autres, et le dit dans la fiche concernée |
| Fusionne chaque pull request | N'en fusionne aucune |

La règle de travail : aucun défaut n'est cru sur parole. Il est d'abord reproduit, puis corrigé, puis vérifié de nouveau
sur la pile complète. Chaque commit de cette reprise porte la mention de Claude.

Claude se trompe aussi. Un de ses tests de paiement échouait une fois sur dix, à cause du refus aléatoire du prestataire
simulé. Personne ne l'a vu avant la fusion : il a mis la vérification de `main` en échec, et a été réparé dans la pull
request suivante.

## Limites connues

- **C'est une démonstration.** Mots de passe d'exemple, pas de HTTPS, prestataire de paiement simulé.
- **Un client ne peut pas commander depuis l'interface**, seulement par l'API.
- **Se déconnecter efface le jeton du navigateur, sans l'annuler sur le serveur** : une copie resterait valable jusqu'à
  24 heures. Il est gardé dans `localStorage`, à revoir avant toute mise en ligne.
- **Les e-mails émis pendant une coupure de Redis sont perdus.**
- **Pas d'alerte automatique** : Prometheus garde les mesures, mais personne n'est prévenu.
- **MailHog n'évolue plus depuis 2020.** Il ne sert qu'à capter les e-mails de la démonstration.

Ensuite, NexusFlow servira de terrain à Vigie, un agent IA d'astreinte qui enquêtera sur ses pannes
([ADR 002](docs/adr/002-observabilite-et-pannes-provoquees.md)).

## Licence

[MIT](LICENSE), Mike E.S. Chokki.
