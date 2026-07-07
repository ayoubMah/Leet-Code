# Déplacement Parcellaire – Qualification 2026

src: https://prologin.org/train/2026/qualification/deplacement_parcellaire

**Level 1 ⋅ Validation weight: 50% ⋅ You solved this problem.**

## Énoncé

Après avoir retrouvé sa machine à voyager dans le temps il y a deux ans, Joseph Marchand continua son voyage. On le retrouve actuellement au ⅩⅩⅡᵉ siècle sur une planète quittée par les humains il y a 142 ans. Avant leur départ, ceux-ci ont stabilisé la planète et laissé une flotte de robots capables de s'auto-entretenir et de gérer toute situation imprévue.

Joseph a rendez-vous avec un contact, Robolide, dans un bâtiment bien précis. Il dispose d'une carte où est indiquée le lieu de rencontre. Pour faciliter les déplacements, les robots ont construit des passerelles reliant les bâtiments de la ville.

Le quartier dans lequel est arrivé Joseph est agencé de manière très précise : vu du ciel, il forme un carré de côté **N**. Les bâtiments de la première colonne sont numérotés de **1** à **N**, ceux de la deuxième colonne de **N + 1** à **2N**, etc.

Les passerelles entre les bâtiments permettent uniquement de se déplacer vers le haut, le bas, la gauche ou la droite.

Pour que Joseph puisse informer Robolide de son arrivée, déterminez la distance minimale qu'il doit parcourir pour rejoindre le bâtiment dans lequel se trouve Robolide.

## Entrée

L’entrée contient :

- Sur la première ligne, un entier : **N**, la taille du côté du quartier.
- Sur la ligne suivante, un entier : **A**, l'identifiant du bâtiment de Joseph.
- Sur la ligne suivante, un entier : **B**, l'identifiant du bâtiment de Robolide.

## Sortie

Afficher, sur une ligne, la distance minimale à parcourir pour rejoindre Robolide.

## Contraintes

### Contraintes de performance

- **Maximum memory usage:** 100000 kilobytes
- **Maximum execution time:** 1000 milliseconds

## Exemples

### Exemple 1

#### Entrée

```text
3
1
9
```

#### Sortie

```text
4
```

#### Note

Nous avons donc bien au moins 4 mouvements avant de relier 1 et 9.

---

### Exemple 2

#### Entrée

```text
5
3
13
```

#### Sortie

```text
2
```
