<div align="center">

# 🎞️ DupFinder

[English](README.md) · **Deutsch**

### Findet doppelte Videos am Bild, nicht nur am Namen oder an der Größe.

**DupFinder sucht unter Windows doppelte Videos nach ihrem Inhalt und zeigt sie dir auf einer lokalen Webseite. Eine EXE, nichts zu installieren.**

*Das Lesen der Videobilder übernimmt FFmpeg. DupFinder kümmert sich um Erkennung, Vergleich und Durchsicht.*

[![Windows x64](https://img.shields.io/badge/Windows-10%2F11%20x64-0078D6?logo=windows)](#-voraussetzungen)
[![Made with Go](https://img.shields.io/badge/Made%20with-Go-00ADD8?logo=go)](MANUAL.md#-building-from-source)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue)](LICENSE)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20me-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Neuestes Release herunterladen](https://github.com/burnersen/DupFinder/releases/latest)** · **[🌐 Webseite](https://tech.burnersen.de/tools/dupfinder/)** · **[🔏 Richtlinie zur Code-Signatur](CODE_SIGNING.md)** · **[☕ Spendier mir einen Kaffee](https://ko-fi.com/burnersen)**

<img src=".github/screenshot.png" alt="Die Webseite von DupFinder mit einer Gruppe: dasselbe Urlaubsvideo als 1080p H.264, 720p HEVC und 480p H.264 nebeneinander, mit Größe, Bitrate, Auflösung und Codec im Vergleich, die größte Datei zum Behalten vorgewählt und die anderen beiden zum Löschen" width="860">

</div>

> 💜 **Gefällt dir DupFinder?** Ein ⭐ auf GitHub ist die einfachste Art, mir das zu sagen, und bringt mehr, als man denkt: Mit genug Sternen bekommen kleine Projekte wie dieses eine kostenlose Code-Signatur, und dann verschwindet die Windows-Warnung für alle. Oder [erzähl mir, wofür du es nutzt](https://github.com/burnersen/DupFinder/issues/new), ich lese jede Nachricht. Schön, dass du da bist!

---

> ⚠️ **Vorher lesen:** DupFinder ist kostenlose Hobby-Software ohne jede Gewähr, die Nutzung erfolgt auf eigene Gefahr. Sieh dir jede Gruppe an, bevor du löschst, und halte Sicherungen von allem, was unersetzlich ist. Mehr im Haftungsausschluss am Ende.

## ⚡ 30 Sekunden, ohne Anleitung

1. `DupFinder.exe` herunterladen, eine einzelne Datei, nichts zu installieren.
2. Mit einem oder mehreren Ordnern starten:
   ```
   DupFinder.exe "D:\Filme" "E:\Sicherung\Clips"
   ```
3. Dein Browser öffnet sich von selbst. Sieh die Gruppen durch und entscheide, was bleibt.

Beim ersten Start holt DupFinder FFmpeg automatisch: nichts einrichten, kein PATH, keine Abhängigkeiten.

---

## ✨ Was DupFinder kann

- 🧠 **Nach Inhalt, nicht nach Namen.** Es nimmt aus jedem Video ein paar Bilder und vergleicht sie über einen Wahrnehmungs-Hash (pHash). So findet es Doppelte auch bei **anderem Container, anderer Auflösung oder neuer Kodierung**, nicht nur Byte für Byte gleiche Kopien (die erkennt es auch, ganz ohne Dekodieren).
- 🪟 **Lokale Webseite.** Jede Gruppe nebeneinander im Vergleich: Vorschaubilder, Größe, Bitrate, Auflösung, Codec und Dauer. Der beste Wert je Spalte ist hervorgehoben, und die größte Datei ist zum Behalten vorgewählt.
- ⌨️ **Schnell per Tastatur.** Geh die Gruppen durch und entscheide in Sekunden (siehe [Tastenkürzel](MANUAL.md#keyboard-shortcuts)).
- 🛡️ **Vorsichtig mit deinen Dateien.** Löschen heißt hier: ab in den **Windows-Papierkorb**, wiederherstellbar. Kann der Papierkorb eine Datei nicht aufnehmen (zu groß, auf einem Netzlaufwerk oder USB-Stick, oder für das Laufwerk abgeschaltet), behält DupFinder die Datei und sagt dir warum, denn Windows würde sie sonst ohne Nachfrage endgültig löschen. Deine Entscheidungen merkt es sich bis zum nächsten Mal, und du kannst sie zurücknehmen.
- 💾 **Mit Zwischenspeicher.** Ergebnisse werden aufgehoben, ein zweiter Durchlauf über dieselben Dateien ist fast sofort fertig: Nur neue oder geänderte Dateien werden untersucht.
- 🔒 **Bleibt auf deinem Rechner.** Die Webseite gibt es nur auf diesem Computer (`127.0.0.1`), geschützt durch einen einmaligen Schlüssel. Nichts wird irgendwohin hochgeladen.

---

## 💻 Voraussetzungen

- Windows 10/11 x64
- FFmpeg: wird beim ersten Start automatisch in den Ordner `bin\` neben der EXE geladen (oder leg dort deine eigene `ffmpeg.exe` und `ffprobe.exe` ab)
- Internet beim ersten Start (nur für diesen einen FFmpeg-Download)

---

## 🛡️ Warnungen von Windows SmartScreen und Virenscannern

Windows oder dein Virenscanner warnt vielleicht beim ersten Start von `DupFinder.exe`. Der ehrliche Grund: **Die EXE ist noch nicht signiert** (Zertifikate kosten Hunderte Euro im Jahr, und das hier ist ein kostenloses Hobby-Projekt). Eine kostenlose Signatur über die [SignPath Foundation](https://signpath.org) ist geplant und vorbereitet, sobald DupFinder dafür bekannt genug ist, siehe [Richtlinie zur Code-Signatur](CODE_SIGNING.md). Bis dahin lösen unsignierte Go-Programme oft Fehlalarme aus.

Jedes Release wird von GitHub Actions aus diesem Repository gebaut ([Release-Ablauf](.github/workflows/release.yml)), nie auf einem privaten PC.

Du musst dem nicht blind vertrauen:

- **Prüfen:** Lade die EXE vor dem Start bei [VirusTotal](https://www.virustotal.com) hoch.
- **Lesen:** Der komplette Quelltext liegt in diesem Repository.
- **Selbst bauen:** siehe [Bauen aus dem Quelltext](MANUAL.md#-building-from-source).

Wenn SmartScreen den Start blockiert: **„Weitere Informationen“ → „Trotzdem ausführen“**.

---

## 📖 Mehr

**[Ausführliche Anleitung](MANUAL.md) (Englisch):** Befehlszeile und Rückgabewerte, Tastenkürzel, Einstellungen für große Sammlungen, wo die Dateien liegen und Bauen aus dem Quelltext.

Fehler gefunden oder einen Wunsch? [Schreib ein Issue](https://github.com/burnersen/DupFinder/issues), Rückmeldungen sind wirklich willkommen.

## ☕ Unterstützen

DupFinder ist kostenlos und entsteht in meiner Freizeit. Wenn es dir geholfen hat, freue ich mich über einen ⭐ oder einen [Kaffee auf Ko-fi](https://ko-fi.com/burnersen), beides ist völlig freiwillig.

## ⚠️ Haftungsausschluss

DupFinder ist kostenlose Hobby-Software, bereitgestellt wie sie ist, ohne jede Gewähr, auf eigene Gefahr. Sieh dir eine Gruppe an, bevor du löschst, und halte Sicherungen von allem, was unersetzlich ist. Soweit das Gesetz es erlaubt, haftet der Autor nicht für Schäden oder Datenverlust. Siehe Abschnitte 15 und 16 der [Lizenz](LICENSE).

## 📜 Lizenz

DupFinder ist freie Software unter der [GNU General Public License, Version 3](LICENSE), und zwar nur dieser Version (`GPL-3.0-only`).

- **Benutzen:** Jeder darf DupFinder kostenlos nutzen, privat und im Beruf, und den Quelltext lesen, ändern und weitergeben.
- **Die eine Bedingung:** Wer DupFinder oder Teile davon weitergibt (unverändert, geändert oder in ein eigenes Programm eingebaut), muss den kompletten Quelltext mitgeben und alles unter derselben Lizenz weiterreichen. Ein geschlossenes, bezahltes Produkt mit DupFinder darin ist also nicht möglich.
- **Kostenlos:** DupFinder ist und bleibt kostenlos. Die offizielle Quelle ist [github.com/burnersen/DupFinder](https://github.com/burnersen/DupFinder): Wer Geld für DupFinder verlangt, verkauft dir etwas, das du hier umsonst bekommst.

Versionen bis einschließlich 1.0.1 standen unter der PolyForm Noncommercial License 1.0.0, alle späteren stehen unter der GPLv3.

### Code-Signatur und Datenschutz

Was signiert wird, wer es freigibt und was DupFinder über das Netz schickt (nur der FFmpeg-Download): [Richtlinie zur Code-Signatur](CODE_SIGNING.md). Zum Deinstallieren löschst du den Ordner, in die Registry wird nichts geschrieben.

### FFmpeg

DupFinder liefert FFmpeg **nicht** mit. Beim ersten Start lädt es einen festgelegten Build von FFmpeg 9.1 auf deinen Rechner (den „full“-Build von [gyan.dev](https://www.gyan.dev/ffmpeg/builds/), etwa 250 MB, festgelegt über Größe und SHA-256 in [`runtime.json`](runtime.json), gespiegelt im Release [`runtime-v1`](https://github.com/burnersen/DupFinder/releases/tag/runtime-v1)), oder du nimmst deine eigene Kopie. Bringt ein Update von DupFinder ein neueres FFmpeg mit, wird ein von DupFinder geladener Build einmal ersetzt, deine eigene Kopie wird nie angefasst. FFmpeg ist ein eigenes Werk des [FFmpeg-Projekts](https://ffmpeg.org) unter eigener Lizenz, DupFinder ruft es als externes Programm auf.
