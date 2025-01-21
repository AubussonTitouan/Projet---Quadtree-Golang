# project-quadtree
Projet de Pierre Guchet et Titouan Aubusson 

# Configuration des Extensions

## ImageMapMaker

Cette extension permet de convertir une image en carte puis la charger automatiquement.

| Nom          | Valeurs                           | Description                               |
|--------------|-----------------------------------|-------------------------------------------|
| Enabled      | `true`, `false`                   | Active ou désactive l'extension           |
| MapMakerFile | Chemin vers un fichier image **png**      | Chemin de l'image **png** à convertir en carte    |
| SaveAs       | Chemin vers un fichier de sortie  | Chemin où sauvegarder la carte générée    |

## ProceduralGeneration

Cette extension génère des cartes de manière procédurale en utilisant le bruit de Perlin.

| Nom    | Valeurs    | Description                               |
|--------|------------|-------------------------------------------|
| Enabled| `true`, `false` | Active ou désactive l'extension           |
| Seed   | Nombre entier   | Graine pour le générateur de bruit de Perlin (**0 = Seed aléatoire**) |
| Size   | Nombre entier   | Taille de la carte générée en pixels       |

## WalkOnWater

Cette extension permet aux personnages de marcher sur l'eau.

| Nom     | Valeurs    | Description                               |
|---------|------------|-------------------------------------------|
| Enabled | `true`, `false` | Active ou désactive l'extension           |

## Animation

Cette extension gère les animations dans le jeu.

| Nom     | Valeurs    | Description                               |
|---------|------------|-------------------------------------------|
| Enabled | `true`, `false` | Active ou désactive l'extension           |
| Water   | `true`, `false` | Active ou désactive l'animation de l'eau |

## SmoothCamera

Cette extension permet d'avoir une caméra fluide.

| Nom     | Valeurs    | Description                               |
|---------|------------|-------------------------------------------|
| Enabled | `true`, `false` | Active ou désactive l'extension           |

## WheelZoom

Cette extension permet de zoomer avec la **molette de la souris**. Lorsque l'extension est désactivé, le zoom est activé mais la molette n'a pas d'impacte sur celui-ci

| Nom     | Valeurs    | Description                               |
|---------|------------|-------------------------------------------|
| Enabled | `true`, `false` | Active ou désactive l'extension           |


