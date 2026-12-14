Die KI-Zentrale findet das beste lokale KI-Modell für deine Hardware, lädt es mit einem Klick und startet einen Coding-Agent dazu.

**Welche Datei?**

| Gerät | Datei |
|---|---|
| Windows (Intel, AMD) | `KI-Zentrale.exe` |
| Windows auf ARM | `KI-Zentrale-arm64.exe` |
| Mac mit Apple-Chip | `KI-Zentrale-mac-apple-silicon` |
| Mac mit Intel | `KI-Zentrale-mac-intel` |
| Linux | `KI-Zentrale-linux-x64`, `KI-Zentrale-linux-arm64` |
| Android-Handy | `KI-Zentrale.apk` |
| Nur ansehen, ohne Installation | `KI-Zentrale-Browser.html` |

**Windows:** Doppelklick. Beim ersten Start meldet Windows eventuell „Der Computer wurde durch Windows geschützt“, weil das Programm nicht signiert ist: „Weitere Informationen“, dann „Trotzdem ausführen“. Im Cockpit auf „Mit einem Klick einrichten“ klicken. Danach startet das beste geladene Modell bei jedem Start von selbst.

**Mac und Linux:** Datei ausführbar machen (`chmod +x`) und starten. Auf dem Mac beim ersten Mal per Rechtsklick „Öffnen“.

**Android:** APK öffnen und Installation aus dieser Quelle erlauben. Die App rechnet entweder selbst auf dem Handy oder nutzt einen PC im WLAN: Am PC unter „Hardware und Einstellungen“ die Freigabe im Heimnetz einschalten, die App findet den PC dann von selbst. Beim ersten Verbinden den Code eingeben, der am PC steht.

Der Signierschlüssel der APK liegt offen im Repository, damit sich neue Fassungen über alte installieren lassen. Die Signatur beweist deshalb nicht, woher eine APK stammt: Lade sie nur hier aus den Releases.
