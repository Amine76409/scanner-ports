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

func TestCible(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "192.168.1.10", "10.0.0.5"} {
		if _, err := verifierCible(ip); err != nil {
			t.Errorf("%s devait être accepté : %v", ip, err)
		}
	}
	for _, ip := range []string{"8.8.8.8", "1.1.1.1"} {
		if _, err := verifierCible(ip); err == nil {
			t.Errorf("%s devait être refusé", ip)
		}
	}
}

func TestTrouveUnPortOuvert(t *testing.T) {
	// on ouvre un vrai port qui dit bonjour
	serveur, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer serveur.Close()
	go func() {
		for {
			c, err := serveur.Accept()
			if err != nil {
				return
			}
			fmt.Fprint(c, "BONJOUR 1.0\x1b[31m\r\n") // avec un code couleur piege
			c.Close()
		}
	}()
	port := serveur.Addr().(*net.TCPAddr).Port
	r := scanner("127.0.0.1", []int{port}, 10, time.Second, func(int, int) {})
	if len(r) != 1 || r[0].Reponse != "BONJOUR 1.0[31m" {
		t.Errorf("mauvais résultat : %+v", r)
	}
}
