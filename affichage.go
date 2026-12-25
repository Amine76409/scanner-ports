package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// codes de couleur du terminal
const (
	vert  = "\033[32m"
	jaune = "\033[33m"
	gris  = "\033[90m"
	gras  = "\033[1m"
	fin   = "\033[0m"
)

// couleur ajoute une couleur, sauf si NO_COLOR est defini
func couleur(c, texte string) string {
	if os.Getenv("NO_COLOR") != "" {
		return texte
	}
	return c + texte + fin
}

// barre affiche l'avancement sur une seule ligne
func barre(fait, total int) {
	const largeur = 40
	plein := fait * largeur / total
	fmt.Printf("\r  %s%s %3d %%", strings.Repeat("█", plein), strings.Repeat("░", largeur-plein), fait*100/total)
	if fait == total {
		fmt.Print("\r" + strings.Repeat(" ", largeur+12) + "\r")
	}
}

