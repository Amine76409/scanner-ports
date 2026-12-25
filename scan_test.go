package main

import (
	"fmt"
	"net"
	"testing"
	"time"
)

func TestLirePorts(t *testing.T) {
	bons := map[string]int{"22": 1, "22,80,22": 2, "8000-8010": 11, "1-3, 5": 4, "tous": 65535}
	for texte, attendu := range bons {
		l, err := lirePorts(texte)
		if err != nil || len(l) != attendu {
			t.Errorf("%q : %d ports, attendu %d (%v)", texte, len(l), attendu, err)
		}
	}
	for _, texte := range []string{"", "abc", "0", "70000", "90-80", "1-", "-5"} {
		if _, err := lirePorts(texte); err == nil {
			t.Errorf("%q devait être refusé", texte)
		}
	}
}

