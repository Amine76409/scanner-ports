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

