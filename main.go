package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"time"
)

func main() {
	cible := flag.String("cible", "127.0.0.1", "la machine à scanner (ton PC ou ta VM)")
	ports := flag.String("ports", "connus", "connus, tous, ou une liste comme 22,80,8000-8100")
	ouvriers := flag.Int("ouvriers", 200, "combien de ports testés en même temps")
	attente := flag.Duration("attente", 500*time.Millisecond, "temps max pour un port")
	sortie := flag.String("json", "", "enregistrer le résultat dans ce fichier")
	flag.Parse()

	liste, err := lirePorts(*ports)
	if err != nil {
		arreter(err)
	}
	if *ouvriers < 1 || *ouvriers > 2000 {
		arreter(fmt.Errorf("ouvriers doit être entre 1 et 2000"))
	}
	ip, err := verifierCible(*cible)
	if err != nil {
		arreter(err)
	}

	fmt.Printf("\n  Scan de %s (%s), %d ports, %d goroutines\n\n", *cible, ip, len(liste), *ouvriers)
	debut := time.Now()
	resultats := scanner(ip, liste, *ouvriers, *attente, barre)
	duree := time.Since(debut)
	sort.Slice(resultats, func(i, j int) bool { return resultats[i].Port < resultats[j].Port })

	afficher(resultats, len(liste), duree)
	if *sortie != "" {
		if err := enregistrer(*sortie, *cible, resultats); err != nil {
			arreter(err)
		}
		fmt.Println("  Enregistré dans", *sortie)
	}
}

func arreter(err error) {
	fmt.Fprintln(os.Stderr, "Erreur :", err)
	os.Exit(1)
}

func enregistrer(fichier, cible string, resultats []Resultat) error {
	donnees, err := json.MarshalIndent(map[string]any{
		"cible": cible, "date": time.Now().Format(time.RFC3339), "ouverts": resultats,
	}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(fichier, donnees, 0o644)
}
