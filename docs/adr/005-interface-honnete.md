# ADR 005 : Une interface qui n'affiche que ce que les services répondent

**Statut** : Accepté le 2026-12-30, à la fusion de la [pull request nº 5](https://github.com/MikeCHOKKI/nexusflow/pull/5)  
**Date** : 2026-12-29  
**Décision** : Mike E.S. Chokki pour une interface honnête (connexion, vraies données, erreurs visibles). Le reste est
proposé par Claude (Anthropic), qui a rédigé cette fiche.

---

## Contexte

L'audit du 2026-12-29 a montré une interface sans connexion, qui affichait 48 millions de FCFA de ventes inventées, un
paiement « Wave » sur des commandes impayées et des services toujours « 99,9 % ». Quand le serveur refusait une
suppression ou un remboursement, l'écran faisait comme si elle avait eu lieu. Pour surveiller un système, un écran faux
est pire que pas d'écran.

## Décision

1. **Une donnée absente se dit.** La passerelle envoie `null` quand le service qui détient un chiffre ne répond pas, et
   l'écran affiche « Indisponible », jamais zéro.
2. **Une modification n'apparaît qu'après l'accord du serveur** : la liste est relue, et un refus reste à l'écran avec
   son explication.
3. **Chaque service compte ce qu'il possède.** L'argent encaissé vient du service de paiement (paiements acceptés, sans
   les remboursements) et le nombre de commandes du service des commandes, pour tous les enregistrements et non les 100
   derniers.
4. **L'état d'un service est le résultat de l'appel qui vient d'être fait**, avec son temps de réponse réel.
   `service-notify` n'a pas d'API à appeler : il n'est pas affiché tant que l'étape de suivi ne le mesure pas.
5. **La connexion est obligatoire** et le menu suit le rôle. Les droits restent vérifiés par la passerelle (ADR 003).
   Une session refusée ramène à la connexion ; une panne du serveur ne déconnecte personne.
6. **Moins de bibliothèques** : `recharts` et `motion` sont remplacés par quelques lignes de CSS et la balise
   `<dialog>`. Les polices sont servies par l'application au lieu de Google.

### Alternatives considérées

- **Afficher le changement tout de suite, puis l'annuler en cas de refus** : plus rapide à l'œil, mais l'écran ment
  pendant l'attente, et c'est le défaut que l'on corrige.
- **Calculer les totaux dans la passerelle** à partir des listes : il faudrait relire toutes les pages à chaque
  affichage.
- **Jeton dans un cookie `HttpOnly`** : mieux protégé contre un script malveillant que `localStorage`, mais il demande
  une protection contre les requêtes forgées et change l'API. À reprendre avant toute mise en ligne.

## Conséquences

- Les totaux supposent une seule devise, le franc CFA. Il faudra les séparer si le catalogue en utilise une autre.
- Le graphique découpe les jours en heure UTC.
- Un client peut consulter le catalogue, ses commandes et ses paiements, mais commander se fait encore par l'API.
