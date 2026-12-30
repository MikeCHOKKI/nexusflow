# ADR 006 : Suivre une demande, mesurer les services et dire leur état réel

**Statut** : Accepté le 2026-12-30, à la fusion de la [pull request nº 6](https://github.com/MikeCHOKKI/nexusflow/pull/6)  
**Date** : 2026-12-30  
**Décision** : Mike E.S. Chokki pour les journaux JSON, l'identifiant de requête, Prometheus et le vrai contrôle de santé
([ADR 002](002-observabilite-et-pannes-provoquees.md)). Le reste est proposé par Claude (Anthropic), qui a rédigé cette
fiche.

---

## Contexte

Mesuré le 2026-12-30 sur la version précédente :

- `/health` donnait la même réponse que tout fonctionne, que deux services soient arrêtés ou que PostgreSQL soit coupé ;
- les six services écrivaient leurs journaux dans des formats différents, sans rien pour relier leurs lignes ;
- l'adresse e-mail du client était écrite en clair quand un envoi échouait ;
- aucun service n'exposait de mesure.

Un agent d'astreinte, comme un humain, ne peut pas enquêter dans ces conditions.

## Décision

1. **Un identifiant par demande.** La passerelle le crée, le rend dans l'en-tête `X-Request-ID` et le transmet en HTTP, en
   gRPC et dans les événements Redis. Celui qu'un client enverrait est ignoré : il pourrait reprendre celui d'un autre.
2. **Une ligne de journal est un objet JSON**, avec les mêmes champs partout : `time`, `level`, `service`, `msg`,
   `request_id`. Chaque demande traitée laisse une ligne `request` avec `operation`, `code` et `duration_ms`. `ERROR` veut
   dire que NexusFlow a échoué, jamais qu'une demande a été refusée à juste titre.
3. **Pas de donnée personnelle dans les journaux** : ni adresse, ni jeton, ni mot de passe. Les numéros de commande et de
   paiement suffisent à enquêter.
4. **Chaque service juge son propre état** en interrogeant ce dont il dépend, en une seconde au plus par dépendance :
   `up`, `degraded` (il travaille sans une dépendance facultative, ici Redis) ou `down`. La passerelle rassemble les
   réponses. L'adresse publique `/health` donne l'état des services ; seul l'administrateur voit ce qui leur manque.
5. **Les mêmes mesures partout** : `nexusflow_request_duration_seconds` (nombre, durée et résultat des demandes),
   `nexusflow_dependency_up`, et `nexusflow_emails_total` pour les notifications. Elles sont lues par Prometheus sur des
   ports internes.
6. **Du code partagé par langage** : `shared/go` pour trois services, `shared/python` pour deux. Le service PHP a sa
   propre version.

Le point 4 remplace le point 4 de l'[ADR 005](005-interface-honnete.md) : l'état affiché n'est plus déduit du chargement
des chiffres, et `service-notify` y figure.

### Alternatives considérées

- **OpenTelemetry** : le standard complet, avec le découpage de chaque demande en étapes. Il ajoute un collecteur et une
  bibliothèque dans quatre langages. L'identifiant suffit ici ; le passage reste possible plus tard.
- **Un outil pour chercher dans les journaux (Loki, Elasticsearch)** : inutile sur une seule machine, où
  `make trace ID=...` fait le travail.
- **Grafana** : écarté pour l'instant. Prometheus a sa propre page de requêtes, et Vigie interrogera son API.
- **Relancer automatiquement un service `down`** : redémarrer ne répare pas une base absente et efface des indices.

## Conséquences

- Une erreur affichée à l'écran porte une référence, que `make trace` retrouve dans tous les services.
- Quand le serveur d'e-mails est injoignable, `service-notify` se dit maintenant `down`. Une adresse correcte avec un
  mauvais mot de passe ne se verrait encore que dans les journaux et dans `nexusflow_emails_total`.
- Les compteurs repartent de zéro au redémarrage d'un service, sauf ceux du service PHP, gardés dans un fichier de son
  conteneur. Prometheus sait gérer les deux cas. Son historique disparaît avec son conteneur.
- Le serveur PHP traite une demande à la fois : Redis coupé, chaque contrôle d'état l'occupe environ une seconde.
- Les traces complètes des erreurs PHP ne sont plus écrites, car PHP y met les arguments, dont l'adresse du client. Il
  reste le type de l'erreur, son message et la ligne du code.
