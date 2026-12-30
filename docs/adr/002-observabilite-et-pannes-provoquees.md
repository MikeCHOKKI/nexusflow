# ADR 002 : Rendre NexusFlow observable, fiable et capable de tomber en panne à la demande

**Statut** : Accepté, remplacé pour les paiements par l'[ADR 004](004-paiements-et-pannes.md)  
**Date** : 2026-12-29  
**Décision** : Mike E.S. Chokki. Fiche rédigée avec l'aide de Claude (Anthropic).

---

## Contexte

NexusFlow doit servir de système surveillé à un agent d'astreinte développé dans un dépôt séparé. Aujourd'hui,
une panne ne peut pas être suivie d'un service à l'autre : il n'y a ni métriques, ni identifiant de requête
commun. La lecture du code montre aussi des défauts de fiabilité :

- un remboursement bloque définitivement les paiements (prouvé par un test) ;
- la liste des paiements vient de la mémoire du service et se vide à chaque redémarrage, alors que Redis
  conserve les paiements 72 heures ;
- le service de notifications s'arrête s'il perd Redis, et rien ne le relance ;
- la passerelle appelle les commandes et les paiements sans délai maximal propre.

## Décision

1. **Démarrage** : pile complète qui démarre avec ses données d'exemple.
2. **Observabilité** : journaux en JSON, identifiant de requête transmis entre services, métriques
   Prometheus, contrôle de santé qui interroge réellement les services.
3. **Fiabilité** : remboursement corrigé, délais maximaux sur les appels, liste des paiements lue dans Redis,
   reconnexion automatique des notifications, tests et intégration continue.
4. **Pannes provoquées** : cinq pannes déclenchables à la demande, **désactivées par défaut**. Le vrai bug du
   remboursement est conservé dans une variante réservée à la démo.

### Alternatives considérées

1. **Ne garder que des pannes artificielles** → moins parlant qu'un vrai bug trouvé dans le projet
2. **Laisser le bug dans la version normale** → un défaut connu ne reste pas dans le code livré
3. **Déplacer les paiements vers PostgreSQL** → plus durable, mais inutile ici : Redis les conserve déjà

## Conséquences

### Positives

- Une panne se suit d'un bout à l'autre, avec ou sans agent
- Redémarrer le service de paiement ne donne plus l'impression d'avoir perdu les paiements

### Négatives

- Quatre langages à instrumenter de façon cohérente
- Du code de panne à maintenir, et à garder inactif en usage normal
- Les paiements restent effacés après 72 heures
