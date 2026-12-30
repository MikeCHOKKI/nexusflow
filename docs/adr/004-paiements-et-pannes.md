# ADR 004 : Paiements durables et résistance aux pannes

**Statut** : Accepté le 2026-12-29, à la fusion de la [pull request nº 4](https://github.com/MikeCHOKKI/nexusflow/pull/4)  
**Date** : 2026-12-29  
**Décision** : Mike E.S. Chokki pour l'enregistrement des paiements dans PostgreSQL. Le reste est proposé par Claude
(Anthropic), qui a rédigé cette fiche.

---

## Contexte

L'audit du 2026-12-29 a montré qu'un remboursement bloquait tous les paiements, que la liste des paiements se vidait
au redémarrage et que la coupure de Redis arrêtait toute l'API. Les tests ont ajouté un constat : huit demandes
simultanées pour une même commande la faisaient payer sept fois.

## Décision

1. **PostgreSQL est la seule mémoire des paiements.** Le service de paiement n'utilise plus Redis.
2. **Une commande n'a qu'un paiement en cours ou accepté**, garanti par un index unique de la base. Payer de nouveau
   rend le premier paiement : après une absence de réponse, on peut donc réessayer sans risque.
3. **Le paiement est enregistré avant d'appeler le prestataire.** Si sa réponse se perd, le paiement reste « en cours »
   et n'est jamais relancé tout seul.
4. **La commande suit son paiement** : confirmée, puis remboursée. Une commande payée se rembourse, elle ne s'annule
   pas. Si elle est annulée pendant le paiement, l'argent est rendu aussitôt.
5. **Chaque attente a une limite** : 0,3 s pour Redis, 5 s pour un service, 8 s pour une commande.
6. **Redis est facultatif.** Sans lui, l'API répond, mais sans cache, sans limite de requêtes et sans e-mails. Un jeton
   révoqué serait accepté ; un compte désactivé reste refusé, car cette information est dans PostgreSQL.
7. **Un service qui plante est relancé par Docker**, et les notifications se réabonnent seules au retour de Redis.

### Alternatives considérées

1. **Garder Redis et y relire les paiements** → ils y expirent après trois jours, et rien n'y empêche un double paiement
2. **Refuser toutes les requêtes sans Redis** → plus strict, mais une panne du cache couperait toute la boutique
3. **Redis Streams pour ne perdre aucun e-mail** → plus sûr, mais à écrire dans trois langages ; à reconsidérer si les
   e-mails deviennent indispensables

## Conséquences

### Positives

- Un paiement survit au redémarrage de son service
- `make outage` coupe puis relance Redis, à chaque pull request, et vérifie que NexusFlow tient
- Une panne interne répond 503, et non 401 ou 404 : le client n'est plus déconnecté à tort

### Négatives

- Les e-mails émis pendant une coupure de Redis sont perdus
- Un paiement resté « en cours » après un arrêt brutal doit être vérifié auprès du prestataire et corrigé à la main ;
  la commande ne peut pas être payée d'ici là
- Une migration à partir de la 003 doit pouvoir être rejouée sans effet, car elle l'est à chaque démarrage
