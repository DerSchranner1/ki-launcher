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

**Neu in 1.2:** kleine Modelle fürs Handy (Qwen3.5 0.8B und 2B, LFM2.5 1.2B, Gemma 4 E2B). Auf Android rechnet die App mit dem RAM, den Android für eine App freimacht, statt nur mit dem gerade freien. Kopplungscodes gelten nur noch zehn Minuten und für ein Gerät, gekoppelte Geräte lassen sich einzeln abmelden, und es gibt einen Offline-Modus ohne automatische Verbindungen. Die Android-App heißt jetzt io.github.hiaselabs.kizentrale: Die alte Fassung einmal deinstallieren, dann die neue installieren.

**Offline-Wikipedia.** Unter „Wissen“ wählst du Deutsch oder Englisch, mit Bildern (Deutsch etwa 50 GB), ohne Bilder (etwa 19 GB) oder nur die Einleitungen (etwa 5 GB). Die App zeigt vorher, wie viel Speicher frei ist und was danach übrig bleibt. Der Download lässt sich anhalten und setzt nach Abbrüchen fort. Im Chat kann das Modell dann in der Wikipedia nachschlagen und nennt die Artikel, die es gelesen hat. Die Pakete und das Leseprogramm kiwix-serve kommen von Kiwix.

**Windows:** Doppelklick. Beim ersten Start meldet Windows eventuell „Der Computer wurde durch Windows geschützt“, weil das Programm nicht signiert ist: „Weitere Informationen“, dann „Trotzdem ausführen“. Im Cockpit auf „Mit einem Klick einrichten“ klicken. Danach startet das beste geladene Modell bei jedem Start von selbst.

**Mac und Linux:** Datei ausführbar machen (`chmod +x`) und starten. Auf dem Mac beim ersten Mal per Rechtsklick „Öffnen“.

**Android:** APK öffnen und Installation aus dieser Quelle erlauben. Die App rechnet entweder selbst auf dem Handy oder nutzt einen PC im WLAN: Am PC unter „Hardware und Einstellungen“ die Freigabe im Heimnetz einschalten, die App findet den PC dann von selbst. Beim ersten Verbinden den Code eingeben, der am PC steht.

Der Signierschlüssel der APK liegt offen im Repository, damit sich neue Fassungen über alte installieren lassen. Die Signatur beweist deshalb nicht, woher eine APK stammt: Lade sie nur hier aus den Releases.
