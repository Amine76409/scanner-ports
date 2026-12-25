# Scanner de ports

## Lancer

Double-clique sur `lancer.bat`, ou :

```
go run .
go run . -cible 192.168.56.10 -ports 1-1000
go run . -ports tous -ouvriers 500 -json resultat.json
```

| Option | Rôle | Par défaut |
|---|---|---|
| `-cible` | la machine | `127.0.0.1` |
| `-ports` | `connus`, `tous` ou `22,80,8000-8100` | `connus` |
| `-ouvriers` | goroutines en même temps | `200` |
| `-attente` | temps max par port | `500ms` |
| `-json` | fichier de sortie | aucun |

## Tests

```
go test
```

Le scanner refuse les adresses Internet. Utilise-le seulement sur tes machines, ou avec l'accord du propriétaire.
