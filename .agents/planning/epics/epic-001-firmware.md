---
epicId: epic-001
title: Firmware Pico W Companion
status: planned
---

# Epic 001 — Firmware Pico W Companion

## Business objective

Transformer le firmware OLED/NATS mono-message existant en un compagnon de session Pi : il comprend le protocole JSON, publie son état, gère les actions display/sleep/wake, et survit aux déconnexions.

## Delivered value

Chaque Pico W devient un terminal réseau autonome qui affiche les messages de session Pi, publie sa disponibilité, et se met automatiquement en veille quand la session se termine.

## Stories

### story-001-01 — Parse JSON protocol & display actions

**Description**: En tant que développeur, je veux que le firmware parse les messages JSON reçus sur NATS et exécute les actions correspondantes (show, clear, sleep, wake), pour que le Pico réagisse aux commandes structurées de l'extension Pi au lieu d'afficher du texte brut.

**Acceptance criteria (BDD)**:
- Given un firmware connecté à NATS, when il reçoit `{"type":"display","action":"show","text":"Hello","sessionId":"abc"}`, then il affiche "Hello" sur l'OLED et met à jour son state à "assigned"
- Given un Pico en état "assigned", when il reçoit `{"action":"clear"}`, then l'écran est vidé mais le state reste "assigned"
- Given un Pico en état "assigned", when il reçoit `{"action":"sleep"}`, then l'écran fait display OFF et le state passe à "idle"
- Given un Pico en état "idle" (sleep), when il reçoit `{"action":"wake"}`, then l'écran fait display ON et le state passe à "assigned" ou "idle" selon sessionId
- Given un message JSON malformé, when il est reçu, then le Pico l'ignore silencieusement (log only)

**Affected components**:
- `pico-nats-firmware/main.go` : remplacer le handler NATS actuel (raw text → `msgChan`) par un parser JSON structuré
- `natsMsg` → `displayMsg` struct avec champs `Type`, `Action`, `SessionId`, `Text`, `MaxChars`

**Dependencies**: none

**Size**: M (2 jours — parser JSON + intégration display existant)

**Technical notes**:
- Le firmware actuel reçoit du texte brut et l'affiche directement. Remplacer par `encoding/json` (dispo dans TinyGo) ou parsing manuel si trop lourd.
- Les actions `sleep`/`wake` utilisent les commandes SH1107 existantes `0xAE`/`0xAF` (display ON/OFF).
- Garder le word-wrap et le scroll auto existants pour le texte affiché.

---

### story-001-02 — Status heartbeat & discovery

**Description**: En tant que développeur, je veux que le Pico publie périodiquement son état sur `pico.{id}.status` et réponde aux pings de discovery, pour que l'extension Pi sache quels Pico sont en ligne et disponibles.

**Acceptance criteria (BDD)**:
- Given un Pico connecté à NATS, when il est en ligne, then toutes les 30 secondes il publie sur `pico.{id}.status` un JSON `{"type":"status","picoId":"pico-01","state":"idle","sessionId":null,"wifiRssi":-45,"uptime":3600}`
- Given un Pico connecté à NATS, when il reçoit un message sur `pico.discovery` avec `{"type":"discovery","action":"ping"}`, then il répond immédiatement avec son status actuel sur `pico.{id}.status`
- Given un Pico après une reconnexion WiFi/NATS, when la connexion est rétablie, then le heartbeat reprend automatiquement
- Given un Pico avec un état "assigned", when il publie son heartbeat, then `sessionId` contient l'ID de la session active

**Affected components**:
- `pico-nats-firmware/main.go` : ajouter goroutine heartbeat, handler discovery, subscription multiple topics
- Protocole NATS actuel : `SUB pico.oled` → `SUB pico.discovery` + `SUB pico.{id}.display`
- `picoID` constant : `pico-01`, `pico-02`, `pico-03`, `pico-04`

**Dependencies**: story-001-01 (JSON protocol, pour avoir les fields `state` et `sessionId` à jour)

**Size**: M (2 jours)

**Technical notes**:
- Utiliser `time.Tick(30 * time.Second)` dans une goroutine dédiée ou intégrer au `displayLoop()` existant.
- Le handler NATS actuel souscrit un seul sujet (`natsSubject`). Remplacer par deux `SUB` lors du connect.
- `wifiRssi` : le driver `cyw43439` expose le RSSI. Si non disponible, mettre `0`.
- `uptime` : `time.Since(startTime).Seconds()`.

---

### story-001-03 — Session tracking & timeout fallback

**Description**: En tant qu'utilisateur, je veux que le Pico affiche "En attente…" si aucun message n'est reçu depuis 60 secondes, pour ne pas rester figé sur un vieux message si la connexion Pi est perdue.

**Acceptance criteria (BDD)**:
- Given un Pico en état "assigned" affichant un message, when 60 secondes s'écoulent sans nouveau message `display`, then l'écran affiche "En attente…" (sans changer l'état "assigned")
- Given un Pico affichant "En attente…", when un nouveau message `display` arrive, then le message remplace immédiatement "En attente…"
- Given un Pico en état "idle" (sleep/display OFF), when 60 secondes sans message, then il n'affiche rien (reste en sleep)
- Given le status bar du Pico, when l'état change, then il reflète l'état courant ("idle", "assigned", "error") dans la ligne de status

**Affected components**:
- `pico-nats-firmware/main.go` : timer `lastDisplayTime` dans `displayLoop()`, fallback texte "En attente…"
- Status bar existante : remplacer le texte statique "NATS OK" par état dynamique

**Dependencies**: story-001-01 (state tracking), story-001-02 (heartbeat — le fallback ne doit pas interférer avec le heartbeat qui continue)

**Size**: S (1 jour)

**Technical notes**:
- Le `displayLoop()` existant a déjà un ticker (scroll). Ajouter un check `time.Since(lastDisplayTime) > 60s` → afficher "En attente…".
- Le status bar (ligne x=0) affiche déjà `statusText`. Le faire évoluer pour refléter `state` + `sessionId` tronqué.
- Format status bar proposé : `[pico-01] assigned abc12` sur 21 caractères max.

---

### story-001-04 — Build & flash 4 Pico variants

**Description**: En tant que développeur, je veux un script de build qui compile 4 firmwares avec des `picoID` différents (`pico-01` à `pico-04`), pour pouvoir flasher les 4 Pico sans duplication manuelle de code.

**Acceptance criteria (BDD)**:
- Given le code source firmware, when j'exécute `make` ou `./build.sh`, then 4 fichiers `.uf2` sont produits : `build/pico-01.uf2`, `build/pico-02.uf2`, `build/pico-03.uf2`, `build/pico-04.uf2`
- Given un fichier `.uf2` produit, when je le flashe sur le Pico W correspondant, then le Pico utilise le `picoID` attendu (vérifiable via le heartbeat status)
- Given les 4 Pico flashés, when ils bootent, then chacun publie son propre `picoID` distinct

**Affected components**:
- `pico-nats-firmware/Makefile` : cibles `build`, `flash-pico01`, `flash-pico02`, etc.
- `pico-nats-firmware/main.go` : `picoID` lu via `-ldflags` ou constante séparée dans un fichier `config.go`

**Dependencies**: story-001-02 (picoID dans le heartbeat)

**Size**: S (1 jour)

**Technical notes**:
- Utiliser `-ldflags "-X main.picoID=pico-01"` pour injecter l'ID au build.
- Makefile cible :
```makefile
build:
	for id in 01 02 03 04; do \
		tinygo build -target=pico-w -scheduler=tasks \
			-ldflags "-X main.picoID=pico-$$id" \
			-o build/pico-$$id.uf2 . ; \
	done
```
- Le WiFi SSID/password et l'IP NATS doivent aussi être configurables (via `-ldflags` ou fichier `wifi_config.go` exclu du repo).
