# Shutdowner

Kleine Windows-11-App mit GUI, die den PC nach einer wählbaren Zeit herunterfährt.

- Schnellwahl: **1 h**, **2 h**, **3 h**
- Eigene Zeit in **Minuten** (Eingabefeld + „Starten“ oder Enter)
- Live-Countdown bis zum Herunterfahren
- **Abbrechen**-Button

Die App nutzt intern `shutdown /s /t <Sekunden>` bzw. `shutdown /a`. Der geplante
Shutdown bleibt also auch aktiv, wenn das Fenster geschlossen wird. Abbrechen geht
dann über die App (erneut öffnen → „Abbrechen“) oder `shutdown /a` in der Konsole.

## Bauen (auch unter Linux/macOS möglich)

```sh
go install github.com/tc-hib/go-winres@latest
go-winres make --arch amd64
GOOS=windows GOARCH=amd64 go build -ldflags="-H windowsgui -s -w" -o Shutdowner.exe .
```
