package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

// Resultat = un port ouvert
type Resultat struct {
	Port    int    `json:"port"`
	Service string `json:"service"`
	Reponse string `json:"reponse"` // ce que le service dit de lui
	Conseil string `json:"conseil,omitempty"`
}

// scanner lance des goroutines ("ouvriers") qui prennent les ports un par un
func scanner(ip string, ports []int, ouvriers int, attente time.Duration, avance func(fait, total int)) []Resultat {
	aFaire := make(chan int)       // les ports a tester
	trouves := make(chan Resultat) // les ports ouverts
	var fait atomic.Int64          // compteur sans risque entre goroutines
	var groupe sync.WaitGroup

	for i := 0; i < min(ouvriers, len(ports)); i++ {
		groupe.Add(1)
		go func() {
			defer groupe.Done()
			for port := range aFaire {
				if r, ouvert := tester(ip, port, attente); ouvert {
					trouves <- r
				}
				fait.Add(1)
			}
		}()
	}
	go func() {
		for _, p := range ports {
			aFaire <- p
		}
		close(aFaire) // plus rien a faire : les ouvriers s'arretent
		groupe.Wait()
		close(trouves)
	}()

	resultats := []Resultat{}
	horloge := time.NewTicker(80 * time.Millisecond)
	defer horloge.Stop()
	for {
		select {
		case r, encore := <-trouves:
			if !encore {
				avance(len(ports), len(ports))
				return resultats
			}
			resultats = append(resultats, r)
		case <-horloge.C:
			avance(int(fait.Load()), len(ports))
		}
	}
}

// tester essaie de se connecter a un port
func tester(ip string, port int, attente time.Duration) (Resultat, bool) {
	adresse := net.JoinHostPort(ip, strconv.Itoa(port))
	c, err := net.DialTimeout("tcp", adresse, attente)
	if err != nil {
		return Resultat{}, false // ferme ou filtre
	}
	defer c.Close()

	s := services[port]
	if s.Nom == "" {
		s.Nom = "inconnu"
	}
	r := Resultat{Port: port, Service: s.Nom, Conseil: s.Conseil}

	// certains services parlent en premier (SSH, FTP, MySQL...)
	r.Reponse = lire(c, 400*time.Millisecond)
	if r.Reponse == "" {
		// sinon on pose une question comme un navigateur
		fmt.Fprintf(c, "HEAD / HTTP/1.0\r\nHost: %s\r\n\r\n", ip)
		r.Reponse = resumerHTTP(lire(c, 700*time.Millisecond))
		if strings.HasPrefix(r.Reponse, "HTTP") && s.Nom == "inconnu" {
			r.Service = "site web"
		}
	}
	r.Reponse = propre(r.Reponse)
	return r, true
}

func lire(c net.Conn, attente time.Duration) string {
	c.SetReadDeadline(time.Now().Add(attente))
	tampon := make([]byte, 1024)
	n, _ := c.Read(tampon)
	return string(tampon[:n])
}

// resumerHTTP garde la 1re ligne et le nom du serveur
func resumerHTTP(texte string) string {
	lignes := strings.Split(texte, "\r\n")
	for _, l := range lignes {
		if strings.HasPrefix(strings.ToLower(l), "server:") {
			return lignes[0] + ", " + strings.TrimSpace(l[7:])
		}
	}
	return lignes[0]
}

// propre enleve les caracteres bizarres (un service peut envoyer n'importe quoi)
func propre(texte string) string {
	texte, _, _ = strings.Cut(strings.TrimSpace(texte), "\n")
	texte = strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) && r != unicode.ReplacementChar {
			return r
		}
		return -1
	}, texte)
	lettres := []rune(texte)
	if len(lettres) > 48 {
		return string(lettres[:47]) + "…"
	}
	return texte
}
