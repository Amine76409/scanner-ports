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

