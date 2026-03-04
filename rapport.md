# Rapport — Crawler Go  
    Nom: Baiyang
    Prénom: Chen
    Numéro d'Étudiant: 23312838

## Résumé
Ce document (2–3 pages) présente l'implémentation d'un crawler en Go, les cas de test, les résultats de benchmarks, les défis rencontrés, les optimisations effectuées et l'approche adoptée pour respecter `robots.txt`. Les fichiers sources sont `Crawler.go`, `benchmark_test` et `Crawler_test.go`.

---

## 1. Présentation de l'implémentation

- Langage : Go
- Fichier principal : `Crawler.go`
- Composants principaux :
  - `Crawl(urls []string) int` : orchestrateur qui lance un pool de workers et agrège les résultats.
  - worker pool : ensemble de goroutines réutilisables lisant les URLs depuis un canal (`urlCh`).
  - `fetch(url string) (string, error)` : récupère le contenu HTML via `http.Client` avec timeout.
  - `extractText(content string) string` : parse HTML (package `golang.org/x/net/html`) et extrait le texte en ignorant `<script>` et `<style>`.
  - `countwords(st string) int` : compte les mots via `strings.Fields`.
  - `checkRobots(rawUrl string) error` : vérifie `robots.txt`, parse avec `github.com/temoto/robotstxt` et utilise un cache thread-safe (`robotsCache` + `robotsMu`).

Architecture succincte :
- Un canal `urlCh` tamponné reçoit toutes les URLs à traiter.
- N workers (paramètre `numWorkers`) lisent `urlCh` et envoient les `Result` dans `resultCh`.
- `Crawl` agrège les `Result` et retourne le total de mots.

Raisons des choix : simplicité, contrôle de la concurrence (prévenir la création massive de goroutines), et respect des politiques `robots.txt` via un parseur existant.

---

## 2. Respect de `robots.txt`

- Pour chaque hôte, le crawler tente de récupérer `/robots.txt`.
- Le contenu est parsé avec la bibliothèque `robotstxt` pour déterminer si le chemin demandé est autorisé pour `User-agent: *`.
- Les données de `robots.txt` sont mises en cache dans `robotsCache` (clé = host) pour éviter des requêtes répétées.
- Si `robots.txt` est absent ou inaccessible, la stratégie actuelle renvoie une erreur de récupération — ceci peut être adapté (par ex. traitement par défaut permissif ou restrictif selon la politique souhaitée).

Aspect éthique : le crawler respecte explicitement `robots.txt` et met en cache pour réduire la charge réseau.

---

## 3. Tests unitaires

Fichier : `Crawler_test.go`.
Cas testés (exemples présents) :
- `TestCountWords` : vérifie `countwords` pour divers cas (chaînes vides, espaces multiples, retours ligne, tabulations, texte multilingue).
- `TestExtractText` : vérifie que le texte est extrait correctement et que les scripts sont ignorés.
- `TestFetchSuccess`, `TestFetchBadURL`, `TestFetchStatusError` : tests de `fetch` avec serveur `httptest` pour valider comportement sur réussite, URL invalide et code d'état non-200.
- `TestCheckRobotsAllow` / `TestCheckRobotsDisallow` : tests qui simulent différents contenus `robots.txt` et vérifient l'autorisation/refus d'accès.
- `TestWorker` / `TestCrawl` : tests d'intégration légers qui exécutent `Crawl` contre des serveurs `httptest` et vérifient le comptage global.

Couverture et qualité :
- Les tests isolent fonctions critiques (parsing HTML, fetch, robots) et couvrent cas d'erreur.
- Améliorations possibles : tests de concurrence (conditions de course), tests de cache `robotsCache`, tests d'échecs réseaux simulés (timeouts, erreurs TCP), et couverture des chemins non-HTTP/HTTPS.

---

## 4. Benchmarks et résultats

Les benchmarks (fichier `benchmark_test.go`) mesurent `Crawl` avec 1, 2, 4 et 8 URLs en exécutant un serveur `httptest` renvoyant HTML simple et un `robots.txt` permissif.

Exemple de résultats observés (machine de test) :

- BenchmarkCrawl1-28  13993 iters  86993 ns/op
- BenchmarkCrawl2-28  12432 iters  96056 ns/op
- BenchmarkCrawl4-28  6169 iters  185115 ns/op
- BenchmarkCrawl8-28  3092 iters  360061 ns/op

Remarques : les valeurs exactes peuvent varier selon le CPU et la charge système. Le benchmark initial sans pool a causé une explosion de goroutines (création de N goroutines par appel résultant en milliers de goroutines durant le benchmark), provoquant des erreurs d'allocation d'OS threads sur Windows. L'introduction d'un worker pool (concurrence limitée) stabilise et réduit la consommation de ressources.

---

## 5. Défis rencontrés

- Variable shadowing : utilisation accidentelle de `:=` lors du parsing de `robots.txt` (création d'une variable locale `robots` qui shadowait la variable extérieure), causant des `nil` et des panic. Corrigé en utilisant `robots, found := robotsCache[host]` puis `robots, err = robotstxt.FromBytes(data)`.
- Concurrence excessive : création d'une goroutine par URL lors des benchmarks a fait exploser le nombre total de goroutines (ex. 8 URLs × 6000 iters → 48k goroutines). Solution : worker pool avec nombre fixe de workers réutilisables.
- Synchronisation du cache `robotsCache` : nécessité d'une protection (`robotsMu`) pour éviter les races.

---

## 6. Optimisations effectuées

- Worker pool : limite le nombre maximal de goroutines simultanées et réutilise les workers.
- Client HTTP global (`client` avec timeout) : réutilisable et évite la surcharge liée à la création répétée.
- Cache `robots.txt` par host pour réduire requêtes réseau.

Possibles optimisations futures :
- Contrôle dynamique du `numWorkers` (basé sur GOMAXPROCS ou heuristiques de latence).
- Pool de connexions HTTP / tuning du `Transport` (MaxIdleConns, IdleConnTimeout).
- Filtrage des tokens non-alphanumériques avant le comptage pour exclure symboles (», |, -, ©, etc.).
- Respect de délais entre requêtes vers un même hôte (politesse).

---

## 7. Conclusion

Le robot est fonctionnel, robuste face aux erreurs réseau simples, respecte `robots.txt` et contient une suite de tests unitaires et des benchmarks. Les correctifs appliqués (fix shadowing, worker pool, cache) améliorent la stabilité et les performances. Le respect éthique de `robots.txt` et la réduction de charge réseau via le cache et la limitation de concurrence répondent aux critères d'évaluation.

---

## 8. Annexes — Exécution et génération PDF

Fichiers sources à soumettre :
- `Crawler.go` (implémentation)
- `Crawler_test.go` (tests)
- `benchmark_test.go` (benchmarks)

Commandes utiles :

```bash
# Exécuter les tests
cd INF2007/Crawler
go test -v

# Exécuter les benchmarks
go test -run="^$" -bench="." -v

# Exécuter le crawler (exemple)
go run Crawler.go
```

Pour convertir ce rapport Markdown en PDF (si `pandoc` est installé) :  

    ctrl + shief + p -> Markdown pdf : export(pdf)

---

## Remarques finales
Ce rapport peut être adapté pour détailler davantage chaque partie (diagrammes d'architecture, logs de profiling, sortie complète des benchmarks). Si vous souhaitez, je peux :
- Générer directement le `rapport.pdf` à partir de `rapport.md` (si `pandoc` est disponible sur votre machine),
- Ajouter des graphiques ou des profils CPU/mémoire,
- Nettoyer et préparer un script de packaging contenant les fichiers à soumettre.


