package main

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
)

// verifierCible accepte seulement ton PC et ton reseau local.
// Scanner la machine de quelqu'un d'autre sans son accord est interdit.
func verifierCible(cible string) (string, error) {
	ips, err := net.LookupIP(cible)
	if err != nil || len(ips) == 0 {
		return "", fmt.Errorf("je ne trouve pas la machine %q", cible)
	}
	ip := ips[0]
	for _, i := range ips { // on prefere l'IPv4
		if i.To4() != nil {
			ip = i
			break
		}
	}
	if !ip.IsLoopback() && !ip.IsPrivate() {
		return "", fmt.Errorf("%s est sur Internet. Ce scanner marche seulement sur ton PC et ton réseau local", ip)
	}
	return ip.String(), nil
}

// lirePorts transforme "22,80,8000-8100" en liste de nombres
func lirePorts(texte string) ([]int, error) {
	switch texte {
	case "connus":
		var liste []int
		for p := range services {
			liste = append(liste, p)
		}
		sort.Ints(liste)
		return liste, nil
	case "tous":
		texte = "1-65535"
	}

	vus := map[int]bool{}
	var liste []int
	for _, morceau := range strings.Split(texte, ",") {
		a, b, intervalle := strings.Cut(strings.TrimSpace(morceau), "-")
		debut, err1 := strconv.Atoi(a)
		fin := debut
		var err2 error
		if intervalle {
			fin, err2 = strconv.Atoi(b)
		}
		if err1 != nil || err2 != nil || debut < 1 || fin > 65535 || debut > fin {
			return nil, fmt.Errorf("ports mal écrits : %q", morceau)
		}
		for p := debut; p <= fin; p++ {
			if !vus[p] {
				vus[p] = true
				liste = append(liste, p)
			}
		}
	}
	return liste, nil
}
