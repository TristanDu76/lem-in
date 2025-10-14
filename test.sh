#!/bin/bash

# Répertoire contenant les fichiers de test
TEST_DIR="./assets"

# Vérifie si le répertoire existe
if [ ! -d "$TEST_DIR" ]; then
    echo "Le répertoire $TEST_DIR n'existe pas !"
    exit 1
fi

# Boucle sur tous les fichiers .txt dans le répertoire
for testfile in "$TEST_DIR"/*.txt; do
    # Vérifie qu'il y a bien des fichiers
    [ -e "$testfile" ] || continue

    echo ""
    echo "=============================="
    echo "Lancement du test : $testfile"
    echo "=============================="
    echo ""

    # Exécute le programme Go avec le fichier de test comme entrée
    # Ici, on suppose que ton binaire s'appelle lemIn et se trouve dans le même dossier
    go run cmd/lemin/main.go "$testfile"

    echo ""
    echo "Appuie sur [Entrée] pour passer au test suivant..."
    read
done

echo "Tous les tests ont été exécutés !"
