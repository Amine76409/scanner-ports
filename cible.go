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

