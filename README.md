# Advent of Code — Go

Je suis lead tech et je garde ici mes solutions Advent of Code, année après année. J’aime comprendre ce que coûtent les choix d’implémentation en temps CPU et en mémoire. Les benchmarks me servent à vérifier les optimisations, pas à les supposer.

## Démarrer

Prérequis : Go (version indiquée dans `go.mod`) et [just](https://just.systems/).

```sh
just
just run 2026 1
just test 2026 1
just bench 2026 1
just report 2026 1
```

`just run` utilise `input.txt` s’il existe dans le dossier du jour, sinon lit depuis stdin. Les inputs restent locaux.

Pour calculer la partie 2 du Day 01 avec l’input local :

```sh
go run ./2026/day01 -mode least 2026/day01/input.txt
```

Le Day 02 exécute la partie 1 par défaut. Pour choisir la partie 2 :

```sh
go run ./2026/day02 -part 2 2026/day02/input.txt
```

## Mesures

Les benchmarks reposent sur `testing.B`. `just bench` lance dix échantillons ; `just bench-quick` est destiné aux essais rapides. Les sorties brutes sont conservées pour `benchstat`. `just perf` mesure le binaire complet et les deux parties ; `just profile` produit des profils CPU et mémoire consultables avec `go tool pprof`. Le format de `performance.json` est versionné dans le champ `schema_version`.

Les résultats varient selon le matériel et la version de Go. `runtime.MemStats.Sys` mesure la mémoire gérée par le runtime, pas la RAM physique. La CI vérifie les tests et le formatage ; ses temps d’exécution ne servent pas de référence.

## Éditions

<!-- generated:editions:start -->
- [2026](2026/README.md)
<!-- generated:editions:end -->
