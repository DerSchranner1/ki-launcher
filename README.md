# KI-Zentrale

Findet das beste lokale KI-Modell für die Hardware, die du gerade hast, lädt es mit einem Klick und startet Chat und Coding-Agent. Läuft auf Windows, Mac und Linux, mit Grafikkarten von NVIDIA, AMD, Intel und Apple oder nur mit dem Prozessor.

## Was sie macht

- **Misst bei jedem Start** Prozessor, RAM (gesamt und gerade frei), Grafikkarte und Grafikspeicher. Ist heute weniger RAM frei, empfiehlt sie heute ein anderes Modell.
- **Empfiehlt drei Modelle**: am schlauesten, ausgewogen, am schnellsten. Für jedes: geschätzte Tokens pro Sekunde, Intelligenz (Artificial Analysis Index v5), Zeit für typische Aufgaben und Downloadgröße.
- **Ein Klick lädt und startet**: llama.cpp wird automatisch geholt (Vulkan- bzw. Metal-Fassung, herstellerunabhängig), das Modell kommt von Hugging Face. Fortschritt, Restzeit und Fehler auf Deutsch.
- **Misst nach dem Start das echte Tempo** und rechnet alle Schätzungen danach mit deinen Werten.
- **Merkt sich alles** und zeigt beim nächsten Start, was sich geändert hat: mehr oder weniger freier RAM, neue Modelle im Katalog.
- **Vergleich mit Cloud-Modellen** (Claude Opus 5.5, Fable 5.2, GPT-6.2, Gemini 4 und andere): Intelligenz gegen Wartezeit für eine Frage, einen Bugfix, ein Feature.
- **Chat** im Browser, **Coding-Agent** mit OpenCode im Projektordner per Klick, Anleitung für Aider und Continue.
- **Handy im Heimnetz**: Chat mit dem Modell auf dem PC. Vom Handy aus geht nur Anzeige und Chat, nichts lässt sich starten oder löschen.

## Neue Modelle ohne Update

Der Modellkatalog liegt in [`catalog/models.json`](catalog/models.json). Das Programm lädt ihn bei jedem Start von GitHub. Ein neues Modell eintragen, pushen, fertig. Zusätzlich zeigt der Reiter „Modelle“ die gerade beliebten GGUF-Modelle von Hugging Face, die noch nicht im Katalog stehen.

## Starten

Programm herunterladen (Releases) und doppelklicken. Unter Windows erscheint beim ersten Start eventuell „Der Computer wurde durch Windows geschützt“: „Weitere Informationen“, dann „Trotzdem ausführen“. Das liegt daran, dass das Programm nicht signiert ist.

Das Konsolenfenster offen lassen. Schließen beendet die KI-Zentrale und das laufende Modell.

Daten (Modelle, llama.cpp, Einstellungen):

- Windows: `%LOCALAPPDATA%\KI-Zentrale`
- Mac: `~/Library/Application Support/KI-Zentrale`
- Linux: `~/.local/share/ki-zentrale`

Optionen: `--port 7777`, `--no-browser`, `--data <Ordner>`.

## Bauen

Go 1.22 oder neuer, keine weiteren Abhängigkeiten.

```
sh tools/build.sh
```

Legt alle Programme und die Browser-Fassung (`dist/index.html`) in `dist/`.

## Aufbau

| Datei | Aufgabe |
|---|---|
| `app/main.go` | Webserver, Schutz gegen fremde Seiten, Heimnetz-Freigabe |
| `app/hw*.go` | Hardware-Erkennung je System, freier Grafikspeicher über llama.cpp |
| `app/runtime.go` | llama.cpp herunterladen und aktuell halten |
| `app/server.go` | Modell starten, Download-Fortschritt, Tempo-Messung, Fehlertexte |
| `app/catalog.go` | Katalog von GitHub, Zwischenspeicher |
| `app/discover.go` | Beliebte Modelle von Hugging Face |
| `app/harness.go` | OpenCode installieren und im Projektordner starten |
| `app/web/index.html` | Oberfläche, Schätzungen, Vergleich (läuft auch ohne Programm) |

Schätzungen beruhen auf Speicherbandbreite und Rechenleistung. Sie sind Richtwerte, bis die erste Messung auf deinem Rechner da ist.
