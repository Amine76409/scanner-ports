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

