<div align="center">

<img src="logo.svg" width="112" height="112" alt="Logo ki-launcher">

# ki-launcher

</div>

Startet lokale KI fürs Coding mit dem passenden Modell – je nachdem, wie viel RAM gerade **frei** ist.

| Profil  | Modell                  | RAM-Bedarf (ca.) | Weg          |
|---------|-------------------------|------------------|--------------|
| Smart   | Qwen4-35B-A3B (IQ4_XS)  | 23 GB            | llama.cpp    |
| Schnell | gpt-oss-20b             | 15 GB            | Ollama       |
| Notfall | Qwen3.5-9B              | 8 GB             | Ollama       |

Danach startet OpenCode mit dem gewählten Modell.

## Voraussetzungen (Windows)

```
winget install Ollama.Ollama
winget install llama.cpp
```
OpenCode: Installer von https://opencode.ai

## Nutzung

- **Programm:** `KI-Start.exe` doppelklicken (bauen: `cd exe && GOOS=windows GOARCH=amd64 go build -o KI-Start.exe .`)
- **PowerShell:** `.\ki-start.ps1` · nur prüfen: `.\ki-start.ps1 -NurPruefen` · Profil erzwingen: `-Profil smart|schnell`

Ungetestet auf Windows; Modellnamen `qwen3.5:9b` und `UD-IQ4_XS` noch prüfen.
