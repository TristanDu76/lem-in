# 🐜 Lem-in

> **Optimiseur de flux de fourmis** - Un algorithme de recherche de chemins optimaux dans un graphe

## 🚀 Installation

Clonez le repository et utilisez le Makefile pour commencer :

```bash
git clone <repository-url>
cd lem-in
```

## 📋 Commandes disponibles

| Commande | Description |
|----------|-------------|
| `make build` | Compile le programme |
| `make clean` | Supprime les fichiers compilés |

## 🖥️ Utilisation

### Lancement basique
```bash
make build
./lem-in <fichier_test>
```
*Exemple : `./lem-in assets/example00.txt`*

### 🎨 Mode Visualisation (Bonus)
```bash
./lem-in <fichier_test> visualizer
```
*Lance une interface graphique interactive pour visualiser le déplacement des fourmis en temps réel !*

### 🧪 Script de test automatique
```bash
./test.sh
```
*Exécute automatiquement tous les fichiers de test présents dans `./assets/`*

## ✨ Fonctionnalités

### 🔍 Algorithmes
- ✅ **DFS (Depth-First Search)** pour trouver tous les chemins possibles
- ✅ **Backtracking** pour identifier les chemins disjoints
- ✅ **Distribution optimale** des fourmis sur les chemins disponibles
- ✅ Calcul du nombre minimal de tours nécessaires

### 📊 Gestion du graphe
- ✅ Parsing de fichiers de configuration
- ✅ Validation des salles (noms uniques, coordonnées uniques)
- ✅ Validation des liens entre salles
- ✅ Détection de la salle de départ (`##start`) et d'arrivée (`##end`)

### 🎮 Visualisation Interactive (Bonus)
- ✅ Interface graphique moderne avec **Ebiten**
- ✅ Affichage en temps réel des déplacements de fourmis
- ✅ Contrôles de lecture : play/pause, avancer/reculer, vitesse ajustable
- ✅ Effets visuels : particules, animations de pulsation, dégradés
- ✅ Statistiques en direct : tours, fourmis actives/terminées, progression
- ✅ Légende et indicateurs visuels pour salles de départ/arrivée

### 🛡️ Validation & Gestion d'erreurs
- ✅ Vérification du nombre de fourmis (minimum 1)
- ✅ Validation du format des fichiers d'entrée
- ✅ Détection des salles isolées (sans liens)
- ✅ Vérification de l'unicité des salles et coordonnées
- ✅ Messages d'erreur colorés et informatifs

## 📁 Structure du projet

```
lem-in/
├── cmd/
│   └── lemin/
│       └── main.go           # Point d'entrée du programme
├── internal/
│   ├── errors/               # Gestion des erreurs et validations
│   ├── input/                # Lecture des fichiers
│   ├── output/               # Formatage de la sortie
│   ├── parser/               # Parsing des données (salles, liens, chemins)
│   ├── pathfinder/           # Algorithmes de recherche de chemins
│   ├── simulator/            # Simulation des déplacements de fourmis
│   └── visualizer/           # Interface graphique (bonus)
├── models/
│   └── models.go             # Structures de données (Ant, Room, Link)
├── utils/
│   └── constants.go          # Constantes et messages
├── assets/                   # Fichiers de test
├── Makefile
├── test.sh                   # Script de test automatique
└── README.md
```

## 📝 Format du fichier d'entrée

```
<nombre_de_fourmis>
##start
<salle_depart> <x> <y>
##end
<salle_arrivee> <x> <y>
<salle1> <x> <y>
<salle2> <x> <y>
...
<salle1>-<salle2>
<salle2>-<salle3>
...
```

### Exemple :
```
3
##start
start 0 0
##end
end 6 0
room1 2 0
room2 4 0
start-room1
room1-room2
room2-end
```

## 🎮 Commandes du Visualiseur

| Touche | Action |
|--------|--------|
| **ESPACE** | Play / Pause |
| **R** | Reset (recommencer) |
| **←** ou **A** | Reculer d'un tour |
| **→** ou **D** | Avancer d'un tour |
| **↑** | Augmenter la vitesse |
| **↓** | Diminuer la vitesse |

## 🎯 Algorithme

1. **Parsing** : Lecture et validation du fichier d'entrée
2. **Recherche de chemins** : DFS pour trouver tous les chemins possibles du départ à l'arrivée
3. **Chemins disjoints** : Identification des ensembles de chemins sans salles communes (backtracking)
4. **Distribution optimale** : Calcul de la meilleure répartition des fourmis sur les chemins disponibles
5. **Simulation** : Génération des mouvements tour par tour
6. **Affichage** : Sortie formatée ou visualisation graphique

## 🎨 Exemple de sortie

```
Turn 1:
Ant 1 -> Room room1
----------

Turn 2:
Ant 1 -> Room room2
Ant 2 -> Room room1
----------

Turn 3:
Ant 1 -> finished on room end
Ant 2 -> Room room2
Ant 3 -> Room room1
----------
```

## 🔧 Technologies utilisées

- **Go 1.21+** : Langage principal
- **Ebiten v2** : Moteur de jeu 2D pour la visualisation
- **Algorithmes** : DFS, Backtracking, Distribution optimale

## 👥 Crédits

Développé avec ❤️ par :
- **Louis-Adrien Debey** (ldebey)
- **Lucas Dunis** (ldunis)
- **Tristan Dumoulin** (tdumouli)

---