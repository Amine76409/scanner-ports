package main

// Service = le nom d'un service et un conseil si le port est sensible
type Service struct{ Nom, Conseil string }

var services = map[int]Service{
	20:    {"FTP données", ""},
	21:    {"FTP", "Mots de passe envoyés en clair : préfère SFTP."},
	22:    {"SSH", "Utilise des clés plutôt qu'un mot de passe."},
	23:    {"Telnet", "Rien n'est chiffré : à couper, utilise SSH."},
	25:    {"SMTP (mail)", ""},
	53:    {"DNS", ""},
	80:    {"HTTP (web)", ""},
	110:   {"POP3 (mail)", ""},
	111:   {"RPC", ""},
	135:   {"RPC Windows", ""},
	139:   {"NetBIOS", ""},
	143:   {"IMAP (mail)", ""},
	389:   {"LDAP", ""},
	443:   {"HTTPS (web)", ""},
	445:   {"SMB (partage Windows)", "À ne jamais ouvrir sur Internet."},
	465:   {"SMTP chiffré", ""},
	587:   {"SMTP (envoi)", ""},
	631:   {"Imprimante (IPP)", ""},
	993:   {"IMAP chiffré", ""},
	995:   {"POP3 chiffré", ""},
	1433:  {"SQL Server", "Une base de données doit rester en local."},
	1521:  {"Oracle", "Une base de données doit rester en local."},
	2375:  {"Docker", "Sans mot de passe, c'est un accès total à la machine."},
	3000:  {"Serveur de dev", ""},
	3306:  {"MySQL", "Une base de données doit rester en local."},
	3389:  {"Bureau à distance", "Très attaqué : passe par un VPN."},
	5000:  {"Serveur de dev", ""},
	5001:  {"Serveur de dev", ""},
	5002:  {"Serveur de dev", ""},
	5173:  {"Vite (dev)", ""},
	5432:  {"PostgreSQL", "Une base de données doit rester en local."},
	5900:  {"VNC", "Écran à distance peu protégé : passe par un VPN."},
}
