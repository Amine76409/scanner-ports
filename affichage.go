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

func afficher(resultats []Resultat, total int, duree time.Duration) {
	if len(resultats) == 0 {
		fmt.Println("  Aucun port ouvert.")
	} else {
		// %-7s ne marche pas bien avec les couleurs, donc on aligne avant de colorer
		fmt.Println(couleur(gris, fmt.Sprintf("  %-7s %-23s %s", "PORT", "SERVICE", "RÉPONSE")))
		for _, r := range resultats {
			fmt.Printf("  %s %s %s\n",
				couleur(vert+gras, fmt.Sprintf("%-7d", r.Port)), fmt.Sprintf("%-23s", r.Service), couleur(gris, r.Reponse))
			if r.Conseil != "" {
				fmt.Println(couleur(jaune, "          ! "+r.Conseil))
			}
		}
	}
	fmt.Printf("\n  %d ouvert(s) sur %d ports, en %s\n\n", len(resultats), total, duree.Round(10*time.Millisecond))
}
