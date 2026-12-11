# Persistentes Ziel: LTTH (`Loggableim/ltth.app`) Konsolidierung, Abnahme & v1.5.0-Fertigstellung (Schritte 1–10)

- **Status:** AKTIV (Wave 0 läuft parallel: Repo-Clone + 6 Analyse-/Vorbereitungs-Subagenten)
- **Erstellt am:** 2026-12-10
- **Ziel-Repository:** `Loggableim/ltth.app` (`C:\Users\proki\Documents\ltth`)
- **Ziel-Version:** `1.5.0`
- **Koordinationsprinzip:** Orchestrator-Session steuert spezialisierte Subagenten (parallel über isolierte Git-Worktrees, wo Änderungen sich nicht überschneiden) und pflegt nach jedem Teilschritt `PERSISTENT_GOAL_STATE.json` sowie (sobald `git clone` abgeschlossen ist) `docs/coordination/PERSISTENT_GOAL_V1_5_0.md`.

---

## Leitplanken & Sicherheitsregeln (verbindlich für alle Subagenten)

1. **Datenschutz & Profilschutz:** Produktive Nutzerprofile, SQLite-Datenbanken, OBS-Produktionsszenen und lokale API-Keys/Secrets dürfen niemals überschrieben, gelöscht oder geleakt werden. Praktische Tests laufen ausschließlich in isolierten temporären Profilen/Verzeichnissen (`C:\Users\proki\AppData\Local\Temp\opencode\ltth-test-*`).
2. **Kein blindes Publishing:** Keine ungefragten GitHub-Releases, Tags oder Force-Pushes auf `origin/main`. Lokale Integrations-Branches werden vollständig getestet; Push/Merge auf GitHub erfolgt kontrolliert nach grünem Gate.
3. **Parallele Worktrees:** Schreibende Subagenten arbeiten auf klar abgegrenzten Dateibereichen bzw. eigenen Git-Worktrees, um Index-Locks und Hunk-Kollisionen auszuschließen.
4. **Qualitäts-Gates pro Schritt:** `eslint` (0 Fehler), betroffene Jest-Suiten (`--runInBand`), `npm run build:css` und `npm run i18n:check`.

---

## Wellenplan & Abhängigkeiten (Execution Waves)

- **Wave 0 (laufend):** Hintergrund-Clone (`git clone --filter=blob:none`) + 6 parallele Tiefenanalyse-Subagenten für Schritte 2–10.
- **Wave 1 (Basis):** **Schritt 1** (`npm install`, Baseline-Build/Lint/Smoke) → unmittelbar gefolgt von **Schritt 2** (Vereinigung `main` + `local-main-2026-10-14` v1.5.0 RC1 + relevante Einzel-PRs #131–#138/#153 auf Integrations-Branch).
- **Wave 2 (Parallele Stabilisierung & Extraktion in Worktrees):**
  - **Schritt 3:** Backend-CI & Windows-Jest-Suiten grün/schnell machen (PR #138, PR #185, Open-Handles-Fix, CRLF/LF Registry-Fix).
  - **Schritt 4:** `cid/lokaler-stand-2026-10-17` (PR #169) zerlegen und echte Feature-/Fix-Pakete sauber extrahieren.
  - **Schritt 9:** Go-Launcher (`build-src/`) & Build-Pipeline (`go.sum`, Test-Helper, Workflow-Go-Version, `.gitignore` / `launcher.exe~`) reparieren.
- **Wave 3 (Feature-Konsolidierung & Ausbau):**
  - **Schritt 5:** Gestapelte `sidekick-host`- & `polecat/*`-PR-Kette (#154–#184) konfliktfrei auf die v1.5.0-Basis integrieren und alle Sidekick-Suiten verifizieren.
  - **Schritt 6:** Echten Animaze-Transport hinter dem Mock-Contract (`lt-f25`) implementieren + harten Gratis-/Kosten-Guard für `openrouter/free` in Sidekick & AnimazingPal durchsetzen.
- **Wave 4 (Praktische System-Abnahmen in isolierten Testprofilen):**
  - **Schritt 7:** Prio-Abnahme 1 & 4 — Music Bot mit echtem MPV unter Windows (IPC, Audiopfad, PID-Cleanup, Issue #165) + Eulerstream SuperFan Feldvertrag & UI/Adapter-Nachweis.
  - **Schritt 8:** Prio-Abnahme 2 & 3 — OBS-Quellen (104 Overlays in isolierter Testszene, ohne Eingriff in produktive OBS-Profile) & Cloudflare Quick Tunnel (`trycloudflare.com` Public-Surface-Whitelist, Reconnect, Redaktion).
- **Wave 5 (Finalisierung):**
  - **Schritt 10:** Prio-Abnahme 5 & 6 — 4-Sprachen- & Layout-Verifikation (`DE/EN/ES/FR`), Dashboard-Lifecycle, Versions-Synchronisation (`1.5.0` über `package.json`, `app/package.json`, `version.json`, Website, Plugin-Store) und fertiges Release-Paket / Abschlussbericht.

---

## Detaillierte Schritt-Spezifikation & Definition of Done (DoD)

### Schritt 1: Lokale Umgebung initialisieren & Baseline prüfen
- **Aufgaben:**
  - Abschluss des `git clone` in `C:\Users\proki\Documents\ltth` verifizieren (`git status`, `git branch -a`).
  - Persistentes Ziel nach `docs/coordination/PERSISTENT_GOAL_V1_5_0.md` spiegeln.
  - `cd app && npm install` unter lokalem Node `v22.22.3` ausführen.
  - `npm run build:css`, `npm run lint` und isolierten Backend-Smoke-Start (`LTTH_SAFE_MODE=true`) inkl. Healthcheck & sauberem Shutdown durchführen.
- **DoD:** `app/node_modules` installiert, CSS-Build & ESLint Exit 0, Server startet und stoppt sauber ohne verwaiste Prozesse.

### Schritt 2: Hauptstrang vereinen (`local-main-2026-10-14` v1.5.0 RC1 + `main` + Einzel-PRs)
- **Aufgaben:**
  - Integrations-Branch `release/v1.5.0-consolidated` auf Basis der Analyse von Subagent 1 anlegen.
  - Die 103 RC1-Commits (`local-main-2026-10-14`, PR #139) mit den neueren `main`-Commits (`#128`, `#129`, `#165`, Website-Hero-Fixes) konfliktfrei vereinen.
  - Noch fehlende eigenständige Fixes aus PRs #131–#138 / #153 (sofern nicht bereits enthalten) gezielt übernehmen.
- **DoD:** Ein einziger konsistenter v1.5.0-Hauptstrang enthält sowohl alle RC1-Änderungen als auch alle aktuellen `main`-Fixes ohne verlorene Commits; betroffene Tests grün.

### Schritt 3: Backend-CI grün & schnell machen
- **Aufgaben:**
  - Workflow-Härtung aus PR #138 (`fail-fast: false`, sinnvolle Job-/Step-Timeouts) in `.github/workflows/backend-ci.yml` übernehmen.
  - JSDOM-/Last-Stabilisierung aus PR #185 (`lt-9iu`: `streammonsters-effects-renderer` & `streammonsters-overlay-language-presenter-v111`) integrieren.
  - Offene Handles / `MaxListeners` / hängende Timer in Jest identifizieren und sauber im Teardown schließen, damit Jest ohne 47-Minuten-Hang terminiert.
  - Windows-CRLF/LF-Prüffehler in `plugin-store-registry.test.js` sowie die beiden Legacy-i18n-Baseline-Ausnahmen (`streamalchemy-ui-i18n`, `plugin-static-form-controls-i18n`) sauber und vertragskonform beheben.
- **DoD:** Lokaler Jest-Gesamtlauf sowie Lint/CSS/i18n-Checks laufen deterministisch grün und ohne Endlos-Hang durch.

### Schritt 4: Lokalen Sicherungs-Branch `cid/lokaler-stand-2026-10-17` (PR #169) zerlegen
- **Aufgaben:**
  - Auf Basis der Baum-Differenzanalyse von Subagent 2 alle 1.399 geänderten Pfade aus `8f81118` in Kategorien trennen: (a) bereits in RC1 enthalten, (b) verworfene Temp-/Build-/Screenshot-Artefakte, (c) echte neue lokale Fachänderungen (z. B. `talking-heads`, `tts`, Plugins, Koordinationsnotizen).
  - Jedes echte Fachpaket in einen sauberen, thematisch getrennten Branch/Commit extrahieren, mit Tests/Lint prüfen und in den konsolidierten Hauptstrang integrieren.
- **DoD:** Alle wertvollen lokalen Arbeiten aus PR #169 sind sauber gerettet, getestet und dokumentiert; keine Temp-/Cache-Altlasten im Baum.

### Schritt 5: Gestapelte `sidekick-host`-PR-Kette (#154 → #184) konsolidieren und integrieren
- **Aufgaben:**
  - Anhand des PR-DAGs von Subagent 3 redundante T1/T2-Drafts bereinigen und die vollständige `app/sidekick-host/`-Architektur auf den konsolidierten v1.5.0-Strang integrieren:
    - Host-Core, Rate-Limiter, Reply-Filter, Templates, ShowPlanner / zeitbasierter Plugin-Timer (#171/#182)
    - Read-Only Live-Chat-Adapter inkl. Fixture & Eulerstream-Reconnect (#170, #173/#174)
    - Music-Bot-Adapter (`!song`, `!play`, `!skip`, `!status`, Per-Viewer-Cooldown — #162, #166, #175, #178, #181)
    - Soundboard-Adapter (`!sound` — #179, #180)
    - Quiz-Show HTTP-Start/Answer + Connect4-Adapter (#167, #168)
    - Offline-Gesamt-Demo (#176), ResponseEngine/Relevance-Coverage (#183) und Modul-README (#184).
- **DoD:** Gesamte `sidekick-host`-Suite + Offline-Gesamt-Demo (`npm run sidekick:demo` / Gesamt-Demo) laufen ohne Netzwerk/Keys zu 100 % grün.

### Schritt 6: Sidekick / AnimazingPal — Echter Animaze-Transport & LLM-Kosten-Guard
- **Aufgaben:**
  - Animaze-Mock-Contract aus PR #172 (`lt-f25`) integrieren und um den echten lokalen Animaze-WebSocket/API-Transport (gemäß `docs/HD-Animaze API-191225-203810.pdf` & bestehenden `animazingpal`-Plattform-Adaptern) mit sauberem Reconnect/Fallback erweitern.
  - Harten Gratis-/Kosten-Guard in `llm-providers.js` / `sidekick-host` & `animazingpal` einbauen: Bei Gratis-Modus (`allowPaidModels: false`, Default für Sidekick-Demo & `openrouter/free`) werden nur explizit kostenlose Modelle (`:free` / `openrouter/free` / lokales `ollama`) zugelassen und unbeabsichtigte Paid-Calls zuverlässig blockiert + getestet.
- **DoD:** Animaze-Transport-Adapter (inkl. Offline-Fallback & Integrationstests) und LLM-Kosten-Guard implementiert, dokumentiert und vollständig mit Jest-Tests abgedeckt.

### Schritt 7: Prio-Abnahme 1 & 4 — Music Bot (echtes MPV unter Windows) & Eulerstream SuperFan
- **Aufgaben:**
  - **MPV (Prio 1 & Issue #165):** Portables/lokales MPV unter Windows bereitstellen bzw. auffinden; in isoliertem Testprofil IPC-Probe-Timeout, Audio-Wiedergabepfad, Queue, Pause/Resume, Seek, Volume, rate-limitiertes stderr-Debug-Log und rückstandsfreien PID-Cleanup praktisch testen und dokumentieren.
  - **Eulerstream SuperFan (Prio 4 & PR #133):** SuperFan-Event-Weiterleitung und Strikttrennung von Fanclub/Subscriber/Teamlevel über Adapter (`EulerstreamAdapter.js`), Rechteprüfung und Dashboard/Overlay mit positiven & negativen Fixtures verifizieren.
- **DoD:** Strukturierter Abnahmenachweis (inkl. PID-Cleanup & Testergebnissen) für Music-Bot-MPV und SuperFan erstellt; etwaige gefundene Bugs behoben.

### Schritt 8: Prio-Abnahme 2 & 3 — OBS-Quellen (104 Overlays) & Cloudflare Quick Tunnel
- **Aufgaben:**
  - **Cloudflare Quick Tunnel (Prio 3):** In isolierter Testinstanz den `trycloudflare.com` Overlay-Tunnel starten/testen: Zugriff auf alle 38 registrierten öffentlichen Overlays, Blockade nicht-öffentlicher Routen/POSTs/Socket-Events (404/Deny), Credential-Redaktion, Stop/Restart mit Hostname-Wechsel.
  - **OBS-Abnahme (Prio 2):** Lokales OBS (`C:\Program Files\obs-studio\bin\64bit\obs64.exe`) ausschließlich mit isoliertem portablem/temporärem Profil/Szene (oder dokumentiertem Abnahme-Harness ohne Berührung produktiver OBS-Profile!) gegen das 104-Quellen-Inventar prüfen (Laden, Rendering, Socket-Update, Fehlerzustand, Cleanup); falls interaktive Nutzerfreigabe/GUI nötig ist, exakt belegen und gezielt abstimmen.
- **DoD:** Vollständiger Nachweis für Public-Overlay-Tunnel sowie OBS-Quellen-Inventar dokumentiert, ohne Veränderung produktiver OBS-Szenen.

### Schritt 9: Go-Launcher & Build-Tooling in `build-src/` reparieren
- **Aufgaben:**
  - Go 1.24.10 Toolchain prüfen (falls lokal fehlend: portables Go 1.24.10 unter `C:\Users\proki\AppData\Local\Temp\opencode\go` für Verifikation nutzen, ohne System-PATH ungefragt zu verbiegen).
  - Fehlende Test-Helper in `build-src/*_test.go` und fehlenden `go.sum`-Eintrag (`github.com/jchv/go-webview2`) reparieren.
  - Go-Versionen in `.github/workflows/` konsistent mit `go.mod` (`1.24.10`) abgleichen.
  - Veraltete Backup-Binaries wie `launcher.exe~` entfernen und `*.exe~` in `.gitignore` aufnehmen.
- **DoD:** `go test ./...` und Go-Launcher-Kompilierung laufen fehlerfrei durch; Workflows und `.gitignore` sind konsistent.

### Schritt 10: 4-Sprachen-Abnahme (`DE/EN/ES/FR`) & Release v1.5.0 finalisieren
- **Aufgaben:**
  - Dashboard-Lifecycle (Prio 5: Connect/Disconnect, leerer/gefüllter Eventverlauf, Profilwechsel, Live-Sprachumschaltung) und 4-Sprachen-Abdeckung (`DE/EN/ES/FR`, Prio 6, inkl. PR #136 Übersetzungsfixes) prüfen.
  - Alle Validierungs-Skripte ausführen: `npm run i18n:check`, `npm run i18n:literals:strict`, `npm run plugins:i18n:check`, `npm run website:locales:check`, `npm run website:contrast:check`, `npm run website:plugins:check`.
  - Versionsnummern auf **`1.5.0`** vereinheitlichen (`package.json`, `app/package.json`, `version.json`, Website-Metadaten/Download-Anzeigen, `CHANGELOG.md`, `docs/SNAPSHOT_STATUS.md`).
  - Abschluss-Gate (Tests, Lint, CSS-Build, `git status` sauber) ausführen und Release-Bereitschaftsbericht vorlegen.
- **DoD:** Alle 4-Sprachen-/Kontrast-/Katalog-Checks grün, Versionsstand überall konsistent `1.5.0`, Arbeitsbaum sauber und merge-/release-bereit.

---

## Fortschritt (Stand 2026-12-11)

Branch: `release/v1.5.0-consolidated`, 77 Commits vor `origin/local-main-2026-10-14`. Nichts gepusht.

### Erledigt
- **Schritt 1:** Setup, `npm ci` (1065 Pakete), better-sqlite3, `build:css`, `lint`, isolierter Safe-Mode-Smoke-Test.
- **Schritt 2:** `main` + PRs #153, #138, #131, #132, #135, #137, #134, #136 als `--no-ff`-Merges, konfliktfrei; PR #136 ohne `output/playwright`-Artefakte.
- **Schritt 3:** Logger-Handle-Leak behoben (stdio-Guard einmal pro Prozess, keine Datei-Transports unter Jest), CI-Workflow gehaertet (`maxWorkers=2`, `workerIdleMemoryLimit`, Pillow), `kill(-1, 'SIGKILL')` im yt-dlp-Runner als Ursache der 49-Minuten-CI-Abbrueche behoben.
- **Schritt 4 (Teil):** Talking Heads 2.0 (M1-M4), Profil-Isolation/LIVE-Fixes, Sidekick-Viersprachigkeit, Chatango-Retirement inkl. Loader/Routen/Store, Store-Testkorrektur (`sourceTree`-Spec verglich gegen leeren Blob).
- **Schritt 9:** `build-src/` und `launcher/` reparieren, verifizierter Runtime-Self-Updater und Shutdown-Handshake uebernommen; `go vet`/`go test` gruen.

### Gates
`lint` 0 Fehler, `build:css` gruen, `i18n:check` `ok: true` mit `findings: []`, Go-Tests gruen, gezielte Jest-Laeufe gruen ausser den dokumentierten Resten.

### Offen
- Schritt 4: Admin-Socket-Auth/Public-Overlay-DTO (4.3), Dashboard/WebGPU (4.5), Backup/Config-Import (4.6), Music-Bot-Haertung (4.8).
- Schritte 5-8: Sidekick-Host-Kette, Animaze-Transport + LLM-Kosten-Guard, MPV-/SuperFan-Abnahme, OBS-104- und Quick-Tunnel-Abnahme.
- Schritt 10: Versionssynchronisation auf `1.5.0` und die vier `streammonsters-release-*`-Vertragstests.
- Bekannt rot: `public-overlay-socket-events`, `webgpu-weather-telemetry-rate-limit` (Baseline-Drift), drei Backup-Tests aus 4.6, Release-/Pages-Bundler-Suiten (brauchen das vollstaendige Skriptset).
