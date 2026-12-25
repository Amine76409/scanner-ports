package main

// Service = le nom d'un service et un conseil si le port est sensible
type Service struct{ Nom, Conseil string }

var services = map[int]Service{
	20:    {"FTP données", ""},
}
