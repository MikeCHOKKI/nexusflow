# ADR 003 : Qui décide des droits, du prix et du stock

**Statut** : Accepté le 2026-12-29, à la fusion de la [pull request nº 3](https://github.com/MikeCHOKKI/nexusflow/pull/3)  
**Date** : 2026-12-29  
**Décision** : Mike E.S. Chokki. Fiche rédigée avec l'aide de Claude (Anthropic).

---

## Contexte

L'audit du 2026-12-29 a montré qu'un simple client pouvait gérer les utilisateurs et les produits, commander un
téléphone de 450 000 FCFA pour 1 FCFA, et que le stock ne baissait jamais. Les services internes étaient aussi
joignables directement, sans connexion.

## Décision

1. **Droits** : la passerelle vérifie l'identité et le rôle. Un client ne voit que ses commandes et ses
   paiements ; ceux des autres sont annoncés comme introuvables. Un compte désactivé est refusé à chaque requête.
2. **Services internes** : ils font confiance à la passerelle. Aucun n'a donc de port ouvert, et PostgreSQL, Redis
   et MailHog ne sont joignables que depuis la machine elle-même.
3. **Prix** : le catalogue fixe le nom, le prix et la devise. Le client n'envoie que le produit et la quantité, et
   le montant d'un paiement est toujours celui de la commande.
4. **Stock** : le service de commandes le réserve auprès du catalogue avant d'enregistrer la commande, en une seule
   opération, tout ou rien. Il le rend si l'enregistrement échoue ou si la commande est annulée.

### Alternatives considérées

1. **Vérifier les droits dans chaque service** → plus sûr si le réseau interne est compromis, mais à écrire dans trois
   langages ; à reconsidérer pour un vrai déploiement
2. **Lire le prix puis baisser le stock séparément** → deux clients pourraient acheter le même dernier article
3. **Le service de commandes modifie lui-même la table des produits** → il dépendrait du schéma d'un autre service

## Conséquences

### Positives

- Les règles sont vérifiées de l'extérieur par `make e2e`, sur la pile complète, à chaque pull request
- Un client malhonnête ne peut agir ni sur le prix ni sur le compte d'un autre

### Négatives

- Une commande est refusée si le catalogue ne répond pas
- Si le service de commandes s'arrête entre la réservation et l'enregistrement, ou si le catalogue répond trop tard,
  le stock reste réservé et doit être corrigé à la main
- Une commande annulée ou remboursée ne peut plus changer de statut
- Un remboursement ne remet pas les articles en stock : rien ne dit qu'ils ont été rendus
