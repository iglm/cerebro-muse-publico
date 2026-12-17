<p align="center"><img src="assets/readme-hero.svg" alt="Öffentliches Muse-Gehirn - Lucas Mateo Tabares Franco" width="100%"></p>

<div align="center">

# 🧠 Öffentliches Muse-Gehirn

### Eine überprüfbare Methode, um Arbeit an KI-Agenten zu delegieren, ohne die Kontrolle zu verlieren

**Lucas Mateo Tabares Franco** · Agronom · Autor · Erbauer überprüfbarer Agenten

[![Licencia MIT](https://img.shields.io/badge/licencia-MIT-2ea44f?style=for-the-badge)](LICENSE)
[![Estado](https://img.shields.io/badge/estado-útil_en_observación-f59e0b?style=for-the-badge)](#veredicto-revisión-2026-12-13)
[![Método](https://img.shields.io/badge/método-productor_≠_verificador-2563eb?style=for-the-badge)](#las-10-reglas)
[![Web](https://img.shields.io/badge/web-lucasmateo.cloud-111827?style=for-the-badge)](https://lucasmateo.cloud)

<p align="center"><a href="README.md">Español</a> · <a href="README.en.md">English</a> · <a href="README.zh-CN.md">中文简体</a> · <a href="README.pt.md">Português</a> · <a href="README.fr.md">Français</a> · <a href="README.de.md">Deutsch</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.ru.md">Русский</a> · <a href="README.hi.md">हिन्दी</a></p>

[Lesen Sie zuerst](OBEDECE-PRIMERO.md) · [Urteil](#verdict-review-2026-12-13) · [Wie es funktioniert](#how-it-works) · [Fehler und Korrekturen](docs/errores-exitos-soluciones.md) · [Produkte und PR s](docs/productos-y-pr.md) · [Synchronisation](SINCRONIZACION.md)

</div>

---

## Stellen Sie Ihren Muse mit Ihren eigenen Erinnerungen wieder her

Dieses repos Itory ist die **Ideen companion** der Beobachtungsgabel [iglm/MEIS](https://github.com/iglm/MEIS)Die Gabel bleibt sauber und beobachtet; hier lebt unsere eigene Methode, so dass jeder seine Muse mit seinen eigenen Erinnerungen wiederherstellen kann, wenn er Konten, Maschinen oder Agenten wechselt. Methode in [recuperacion/METODO-RECUPERAR-TU-MUSE.md](recuperacion/METODO-RECUPERAR-TU-MUSE.md), Analyse in [recuperacion/ANALISIS-MEIS-2026-12-14.md](recuperacion/ANALISIS-MEIS-2026-12-14.md)und unser eigenes Tool in `recuperacion/recuperar_muse.py` (Hash-Manifest, geheimer Scan und Dry-Run-Wiederherstellungsplan).

---
## Was dies ist

Dies ist die **Zwillingshirn** eines realen Systems für die Arbeit mit KI-Agenten. Es wird neben dem privaten Gehirn aktualisiert, aber nur die Methode, die Beweise und die Lektionen, die geteilt werden können, werden hier veröffentlicht.

| Privates Gehirn | Öffentliches Gehirn |
|---|---|
| Volles Gedächtnis, interne Entscheidungen, persönlicher Kontext | Methode, Fehler, Erfolge, Fixes, überprüfbare Ergebnisse |
| Zugangsbeschränkung | Offene Lektüre unter der MIT Lizenz |
| Operationelle Quelle der Wahrheit | Sanierte öffentliche Schaufenster und Archiv |

> **Go lden Regel:** Nichts persönliches, reserviertes, drittes oder irgendwelches.
> Credential jemals hier eintritt. Wenn eine Lektion nicht erzählt werden kann, ohne aufzudecken
> Private Daten, wir erzählen das Muster, nicht die Daten.

> **Kanonisches Tor:** Eine neue AI liest [`OBEDECE-PRIMERO.en.md`](OBEDECE-PRIMERO.md)
> in vollem Umfang zuerst, dann nur die aktuelle Regel, die seine Mission braucht; es ist nicht
> Lesen Sie jedes repo. Wenn ein anderes Dokument in diesem repo dem Gatter widerspricht,
> Das Tor und die letzte Bestellung des Autors gewinnen.

## Urteil (Prüfung 2026-12-13)

**Das Delegationssystem funktionierte; es war kein Misserfolg. Es ist noch nicht vollautomatisch.**

Offizieller Status von 2026-12-13: **nützlich unter Beobachtung** (Metriken und Ergebnisse auf dieser Seite tragen ihr Datum; sie sind kein ständiges Versprechen ohne erneute Überprüfung).

- ✅ Mehrere Agenten lieferten Produkte und Überprüfungen parallel.
- ✅ Ein Messenger-Agent ging von der Nicht-Behauptung von Arbeit zu einer eigenen Forderung, nach Priorität.
- ✅ Unabhängige Prüfer haben echte Duplikate und Defekte erfasst.
- ⚠️ Einige Agenten benötigen noch einen Watcher und eine saubere Sonde.
- ⚠️ Peer-Verifizierungen können sich verzögern, wenn es kein rollenbasiertes Wecken gibt.

## So funktioniert es

Die vollständige Reise ist in den drei Diagrammen unter [Workflows](#-workflows)Hier ist nur die küche in einfachen worten.

### Die Küche in einfachen Worten

| Staat | Was es bedeutet |
|---|---|
| 🕐 **Schlange** | Bestellung wartet auf einen Koch |
| 🔥 **Auf dem Herd** | Agent arbeitend, mit Herzschlag |
| 🔔 **Bei der Überprüfung** | Geschirr bereit unter der Glocke; jemand anderes schmeckt es |
| ✅ **Serviert** | Erledigt und mit Beweisen abgeschlossen |
| ⛔ **Dauerbetrieb** | Etwas stoppt es, und wir sagen, was |

## Die 10 Regeln

1. **Wer produziert, genehmigt nicht.** Der Verifier ist immer jemand anderes.
2. **Claiming ist nicht liefern.** Lieferung = repo rt auf dem Server, erneut lesen, mit einem Fingerabdruck.
3. **Priorität vor dem Alter** wenn Geld oder eine Frist auf dem Spiel steht; FIFO innerhalb jeder Priorität.
4. **Beobachter alle 150 Sekunden** für Arbeitnehmer und Prüfer.
5. **Reine Sonde** vor dem Aufruf eines Agenten automatisch: kein menschliches Eingreifen.
6. **Live-Verifizierung am selben Tag** vor dem Öffnen eines externen PR.
7. **Das Schaufenster spiegelt die wahre Quelle**Es genehmigt oder schließt sich nie von selbst.
8. **Leerlauf-Ressourcen werden eingesetzt**Oder wir erklären, warum nicht.
9. **Externe Handlungen unter eigenem Namen** auf die ausdrückliche Genehmigung warten, Stück für Stück.
10. **Jede Lektion wird dokumentiert** mit Fehlern, Ursachen, Korrekturen und Beweisen.

## Die 4 dauerhaften Regeln (2026-12-13)

1. **Offene Wahl der effizientesten Sprache auf Ubuntu.** Wählen Sie vor dem Codieren die Sprache oder das Werkzeug, das für diese konkrete Aufgabe am besten geeignet ist (Go, Rust, Java, C/C ++, Node/TypeScript, Bash/awk/jq, Python oder ein anderes), Wägegeschwindigkeit, memory/concurrency, Bereitstellung und das Ökosystem von repo. Keine Python durch Trägheit: Go für CLIs, große files/JSON/CSV, Warteschlangen und Binärdateien; Rust für kritische Leistung; Python, wenn das Projekt bereits in seinem Ökosystem lebt oder das kurze Skript keinen Engpass hat. Die Wahl wird in 1-2 Zeilen gerechtfertigt und im selben Zyklus ausgeführt. Einzelheit: [Sprachauswahlregel](docs/regla-seleccion-lenguaje-ubuntu.md).
2. **Ideeninitiative + vollständige Ausführung.** Wenn Sie eine Datei, ein Backup, ein Skript oder einen Fortschritt überprüfen, schlagen Sie unaufgefordert Verbesserungen vor und führen Sie, wenn der Schritt klar und reversibel ist, diese aus und liefern Sie sie im selben Zyklus, ohne die Aufgabe zurückzugeben oder kleinere Details zu verzögern (Annahme angegeben). Einzelheit: [Proaktivität Ideen → Aktion → Persistenz](docs/regla-proactividad-ideas-accion.md).
3. **Permanent README Standard.** Jedes erstellte oder modifizierte repo trägt eine klare, vollständige README auf eigene Initiative: Was es in 2-3 Zeilen löst, konkrete Merkmale, structure/flow, Installation oder Verwendung mit sauberen Beispielen, datiertem Status und Privatsphäre ohne Schlüssel oder private Daten. Einzelheit: [README-Standard](docs/regla-estandar-readme.md).
4. **Kontinuierliche Persistenz im Gehirn.** Wertvolle Ideen, technische oder sprachliche Entscheidungen und abgeschlossene Ausführung werden im memory/brain und in der Warteschlange ohne private Daten oder Anmeldeinformationen aufgezeichnet, um die Kontinuität über Sitzungen und Überprüfungen hinweg zu gewährleisten.

## Ergebnisse, die diese Methode bereits hervorgebracht hat (Stand 2026-12-11, geprüft 2026-12-13)

| vorn | Ergebnis |
|---|---|
| Verkaufbare Produkte | 5 Produkte zur Verifizierung geliefert; Ranking mit Preisen und Tests |
| Markt | Marktplatzforschung, Vergleichbare, Preise, internationale Zahlungen |
| Große Missionen | Zwei Forschungsmissionen 25/25 in Verifikation |
| Querverifizierung | Zwei lokale Agenten fingen Duplikate und Formfehler |
| GemBridge | 4 PR s fusioniert mit Kredit + 1 Design mit Co-Autorschaft angenommen |
| Restaurant | Visual Board mit der echten Warteschlange verdrahtet, alle 5 Minuten synchronisiert |
| PR Beiträge | Korrigierte Nutzung – Verbesserung – PR-Methode: keine tatsächliche Nutzung und reproduzierte Reibung, keine PR; Listenjagd wurde abgebrochen |

## Repository-Karte

### 1. Start und Basisregeln

| Dokument | Inhalt |
|---|---|
| [Lesen Sie zuerst](OBEDECE-PRIMERO.md) | Canonical Start Gate: gewinnt über frühere Dokumente |
| [Eiserne Regeln](docs/reglas-hierro-cerebro.md) | Kein Beweis, nicht abgeschlossen; keine Ausführung, kein Erfolg; niemals Geheimnisse in Dateien |
| [Keine Spiegelung / Lesen Sie zuerst](docs/regla-cero-espejo-leer-primero.md) | Lesen Sie die realen Quellen, bevor Sie eine Meinung abgeben; Paraphrasieren Sie die Bestellung nicht als Plan |
| [Warnen, nicht blockieren](docs/regla-advertir-no-bloquear-barreras.md) | Reversible graue Barrieren: Warnen mit Daten, entscheiden informiert, harte Grenzen |
| [Start-up-Diät und saubere Dokumentation](docs/regla-dieta-inicio-documentacion-limpia.md) | Leichtes Start-up und kompaktes Gehirn, Detail on Demand |
| [Idee Containment Filter](docs/regla-filtro-contencion-ideas.md) | Parallele Idee in 1 Zeile, ohne eine Front zu öffnen, bis sie priorisiert ist |
| [Proaktivitätsideen→Aktion→Beharrlichkeit](docs/regla-proactividad-ideas-accion.md) | Ideen proaktiv angeboten, im selben Zyklus ausgeführt und aufgezeichnet |
| [Main Agent löst sich alleine](docs/regla-agente-principal-resuelve-solo.md) | Tägliche Arbeit ohne Splitting; Splitting nur, wenn lange, parallelisierbare oder eine zweite Überprüfung erforderlich ist |
| [Betriebsbedingte Anpassungen](docs/regla-ajustes-operacion.md) | Warteschlange zuerst, Ton, Arbeiter und Schluss mit Beweisen |
| [Go Ogle-Richtlinien](docs/regla-politicas-google.md) | Offizielle API, ohne rotierende Konten oder Ausweichen Filter |
| [Wohnräume](docs/regla-espacios-vivos.md) | Kein Raum wird tot geboren: echte Quelle, sichtbares Datum und Bestätigung |

### 2. Delegation, Warteschlangen, Verifizierung und Kontingente

| Dokument | Inhalt |
|---|---|
| [Übertragungsmethode](docs/metodo-delegacion.md) | Rollen, Schlange, Glocke, Herzschlag, saubere Sonde und Tore |
| [Regel für die Warteschlange](docs/regla-cola-misiones.md) | S/M/L Warteschlange, Selbststart und Selbstfortschritt verifiziert durch erneutes Lesen |
| [Großes Arbeitnehmersystem](docs/sistema-muses-grandes-trabajadores.md) | Große Aufgaben, kontinuierliche Warteschlangen und niemand im Leerlauf |
| [Niemand müßige Regeln](docs/reglas-nadie-ocioso.md) | Sofortige Umwidmung beim Abschluss und das Beste aus dem Tag machen |
| [Niemand untätig: ein Unternehmen, das produziert](docs/nadie-ocioso-empresa-que-produce.md) | Vollständige Entwicklung der kontinuierlichen Produktionsregel |
| [Prompt und Loop Engineering](docs/ingenieria-prompts-y-loops.md) | Schleifen mit einem Zielstopp und einer anderen Prüfstelle |
| [Selbstgenügende Aufforderungen](docs/regla-prompts-autosuficientes.md) | Eine vollständige Eingabeaufforderung, die nicht von Fragen an den Autor abhängt |
| [Blockieraufforderungen](docs/regla-prompts-en-bloque.md) | Ein kopierbarer Block pro Agent, Erklärung außerhalb des Blocks |
| [Ökosystemkarte und Kontinuität](docs/mapa-ecosistema-continuidad.md) | Systemteile und Startprotokoll in einem neuen account/session |
| [GemBridge und Restaurant](docs/gembridge-y-restaurante.md) | Upstream-Beiträge und Visual Board |
| [GemBridge-Stabilisierung: ehrliches Design](docs/estabilizacion-gembridge-diseno-honesto.md) | Aufwachen, Aufhängen, Containment, Rausch- und Lichtspeicher |
| [GemBridge Stärkung](docs/fortalecimiento-gembridge.md) | Rückverfolgbarkeit in der Warteschlange, companion-Qualität und umsetzbare Hinweise |
| [GemBridge v0.11.3: Integration und Redeployment](docs/gembridge-v0113-integracion-redespliegue.md) | Integration verifiziert mit CI und Paarungen intakt (2026-12-13) |
| [Go companion: volle Parität](docs/gembridge-companion-go-paridad.md) | Parität der Python companion in Go, 46 MCP Werkzeuge |
| [Go companion: Verbesserungen des Ökosystems](docs/gembridge-companion-go-ecosistema.md) | Ehrliche Zündung, Neuzuweisung, Eindämmung, Lärmschutz und Lichtspeicher |

### 3. Lesen, Suche, Werkzeuge und PRs

| Dokument | Inhalt |
|---|---|
| [Sprachauswahl auf Ubuntu](docs/regla-seleccion-lenguaje-ubuntu.md) | Die effizienteste Sprache pro Aufgabe, ohne Python durch Trägheit |
| [Lesen X mit muse-xkit](docs/regla-lectura-x-muse-xkit.md) | Offizielle Route zum Lesen von X-Links, saubere Gabel + täglich companion |
| [Lesen von Facebook mit einem companion](docs/regla-lectura-facebook-companion.md) | Öffentliche Metadaten ohne Account; Login Wall = nicht lesen |
| [Turbovec: Verwendung](docs/uso-turbovec.md) | Offizielle lokale Suche, Indizes nach Korpus und Privatsphäre |
| [Turbovec überall](docs/turbovec-en-todo.md) | Hard Guards für private Indizes und Sunday Review |
| [Verwenden, verbessern, PR](docs/sistema-repo-usar-mejorar-pr.md) | Wählen Sie ein gebrauchtes repo, echte Reibung, minimales Patch, PR, ohne darauf zu bestehen |
| [Mission 120 PR Korrektur](docs/correccion-mision-120-pr.md) | Warum Listenjagd fehlgeschlagen ist und welche Methode sie ersetzt |
| [Upstream und Konsolidierung](docs/regla-upstream-consolidacion.md) | Saubere Spiegelgabel, täglich companion und nichts wird ohne Überprüfung gemischt |
| [README-Standard](docs/regla-estandar-readme.md) | Eine komplette README auf eigene Initiative in jedem Haus repo |
| [README mit graphischen Flows](docs/regla-readme-flujos-graficos.md) | Architektur, Nutzung und Verifikationsdiagramme in jedem repo |
| [Produkte und PR s](docs/productos-y-pr.md) | Kommerzielle Rangliste und Beiträge mit der korrigierten Methode |

### 4. Nachverfolgung und Kontinuität

| Dokument | Inhalt |
|---|---|
| [Fehler, Erfolge und Lösungen](docs/errores-exitos-soluciones.md) | Ursache und Behebung für jeden echten Fehler |
| [Lernen](docs/aprendizaje.md) | Konsolidierte Lektionen und die Regeln, die bleiben |
| [Lernen von Chase](docs/aprender-de-chase.md) | Lektionen des leichtgewichtigen Agenten, die auf die Gehirne angewendet werden: lokale Hände, fortlaufender Kontext, ehrlicher Zustand und Privatsphäre durch Konstruktion |
| [Synchronisation](SINCRONIZACION.md) | Wie es in Schritt bleibt, ohne die private Seite zu lecken |
| [Update 2026-12-11](docs/actualizacion-2026-12-11.md) | PR s, Produkte, Restaurant und Beobachter an diesem Datum |
| [Warteschlange und Entscheidungen Zustand 2026-12-12](docs/estado-cola-decisiones-2026-12-12.md) | Datierte Momentaufnahme von Warteschlangen und Entscheidungen |
| [Repo Zustand und Hygiene 2026-12-12](docs/estado-higiene-repos-2026-12-12.md) | Datierte Momentaufnahme der repos Itory Hygiene |
| [Start-up: On-Demand Index](docs/arranque-indice-bajo-demanda.md) | Index außerhalb des festen Start-ups, bei Bedarf konsultiert |
| [Löschung von 5 Forks autorisiert 2026-12-12](docs/borrado-5-forks-autorizado-2026-12-12.md) | Einmalige Ausnahme mit einem Backup, keine allgemeine Regel |
| [Löschung von gestion-sica und OpenMAIC 2026-12-13](docs/borrado-gestion-sica-openmaic-2026-12-13.md) | Altes repo mit einem Backup und einer aktualisierten Gabel gelöscht |

## 🔀 Arbeitsabläufe

Die Methode wird in drei Diagrammen erzählt: die Teile, aus denen sie besteht, die Reise eines Auftrages von der Ankunft zum Servieren und das Tor, das jeden davon abhält, Gutes zu nennen, was niemand überprüft hat.

### 1. Architektur

```mermaid
flowchart TB
  A["Menschliche Ordnung"] --> B["Warteschlange mit Priorität und Ticket"]
  B --> C["Bell, die die richtige Rolle weckt"]
  C --> D["Herstellervertreter"]
  D --> E["Bericht mit Beweisen auf dem Server"]
  E --> F["Prüfer, der sich vom Hersteller unterscheidet"]
  F --> G["Schließungs- oder Korrekturprotokoll"]
  G --> H["Sanitierte Lektion in diesem öffentlichen Gehirn"]
```

### 2. Arbeitsablauf / Schritt-für-Schritt-Nutzung

```mermaid
flowchart LR
  A["1. Erfassen Sie den Auftrag mit Priorität"] --> B["2. Beantragen Sie eine Mission pro Spur"]
  B --> C["3. Ausführen und verlassen Sie eine überprüfbare repo rt"]
  C --> D["4. Benachrichtigen Sie den Prüfer, niemals selbst genehmigen"]
  D --> E["5. Empfangen Sie das Urteil: Es funktioniert oder es wird behoben"]
  E --> F["6. Nimm die nächste Mission aus der Schlange"]
```

### 3. Verifizierung und Qualität

```mermaid
flowchart TB
  A["Lieferung des Erzeugers"] --> B{"Unterscheiden sich Produzent und Prüfer?"}
  B -->|Nein| C["Ungültiges Urteil: Überprüfung wird neu zugewiesen"]
  C --> A
  B -->|Ja| D["Review gegen die Quelle, nicht die Zusammenfassung"]
  D --> E{"Vollständige, reproduzierbare Beweise?"}
  E -->|Ja| F["Mit einem Bescheid erfasste Schließung"]
  E -->|Nein| G["Spezifische Beobachtungen zu fixieren"]
  G --> A
```

## Ökosystem

- [agent-ops-verification](https://github.com/iglm/agent-ops-verification) — watchdog, leases, unterzeichnete Urteile
- [cola-restaurante-misiones](https://github.com/iglm/cola-restaurante-misiones) — Visual Mission Board
- [gembridge-companion](https://github.com/iglm/gembridge-companion) — Warteschlange, Priorität, Überprüfung
- [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) — das gleiche companion in Go, einzelne binäre
- [GemBridge (Fork)](https://github.com/iglm/GemBridge) MCP Gateway
- [Buchkatalog](https://github.com/iglm/lucas-mateo-books-catalog) - 115 Bücher mit DOI s (Schnitt 2026-12-11)
- [agro-field-tools](https://github.com/iglm/agro-field-tools) — Feldwerkzeuge
- [finca-bean-ledger](https://github.com/iglm/finca-bean-ledger) — Buchführung für Kaffeebetriebe

## Autor

**Lucas Mateo Tabares Franco** Sevilla, Valle del Cauca, Colombia Agronom, Autor von technischen Büchern mit DOI s und Erbauer von überprüfbaren Agentensystemen.

Web: https://lucasmateo.cloud · GitHub: https://github.com/iglm

<!-- donaciones-lucas-mateo -->
## Dieses Projekt unterstützen

Dieses Projekt ist frei und Open Source unter seiner Lizenz, und es wird so bleiben. Wenn Sie es nützlich finden und die Arbeit von Lucas Mateo Tabares Franco unterstützen möchten, können Sie eine freiwillige Spende tätigen. Spenden ist nicht erforderlich, um es zu verwenden, kauft keine Funktionen oder Unterstützung und ändert nicht die Lizenz.

- **Binance Pay ID (Binance UID):** `73300140`

<details>
<summary>Kryptowährungsspende</summary>

- **USDT (BEP20 / BNB Smart Chain Netzwerk):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (Bitcoin-Netzwerk):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (Tron / TRC20 Netzwerk; Mindesteinzahlung > 0.99 TRX):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Verwenden Sie nur das Netzwerk, das für jedes Asset angezeigt wird; das Senden in ein anderes Netzwerk kann zu Geldverlusten führen.
</details>

## Lizenz

MIT. Verwenden Sie es, passen Sie es an und zitieren Sie die Quelle. Die methode wird geteilt; private daten sind nicht.

---

*Closing (Review 2026-12-13): aktiv und gepflegt durch das Haus. Verwendung: Beginnen mit `OBEDECE-PRIMERO.en.md` Befolgen Sie nur die Links, die Ihre Mission benötigt. Keine Schlüssel, tokens, oder private Daten in diesem README; Geheimnisse leben außerhalb des repos-Itorys, im sicheren Tresor. Autor: Lucas Mateo Tabares Franco.*

## Herkunftsnachweis und Lizenz

Dankeschön **Armorys** und die Mitwirkenden von [MEIS](https://github.com/Armorys/MEIS), ein MIT-lizenziertes Projekt, aus dem Ideen für dieses companion geerntet wurden. Kein MEIS-Code wurde kopiert oder ausgeführt; die Implementierung hier ist unsere eigene. Ursprungsbekanntmachung: `Copyright (c) 2026 MEIS contributors`, MIT Lizenz.
