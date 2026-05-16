---
status: ready
stepsCompleted: [1, 2, 3, 4, 5, 6, 7, 8, 9]
lastUpdated: 2026-05-16
---

# Architecture — Pi × NATS × Pico Companion

> Technical decisions derived from the PRD. YOLO project — lightweight architecture.

## Overview

```
┌──────────────────────────────────────────────────────────┐
│  HOST MACHINE (MacBook)                                  │
│                                                          │
│  ┌────────────────────┐    ┌─────────────────────────┐   │
│  │  Pi (coding agent) │    │  NATS Server (broker)   │   │
│  │                    │    │  localhost:4222          │   │
│  │  ┌──────────────┐  │    │                         │   │
│  │  │ Extension TS │──┼────┤  topics:                │   │
│  │  │              │  │ NATS│  pico.{id}.display     │   │
│  │  │ hooks Pi:    │  │    │  pico.{id}.status       │   │
│  │  │ session_start│  │    │  pico.discovery         │   │
│  │  │ turn_start   │  │    └─────────────────────────┘   │
│  │  │ turn_end     │  │                                  │
│  │  │ message_end  │  │    ┌─────────────────────────┐   │
│  │  │ agent_end    │  │    │  LLM (via Pi)           │   │
│  │  │ session_     │  │    │  génère messages        │   │
│  │  │   shutdown   │  │    │  ≤120 caractères        │   │
│  │  └──────────────┘  │    └─────────────────────────┘   │
│  └────────────────────┘                                  │
│                                                          │
└──────────────────────┬───────────────────────────────────┘
                       │ WiFi local
         ┌─────────────┼─────────────┬──────────────┐
         ▼             ▼             ▼              ▼
    ┌────────┐   ┌────────┐   ┌────────┐   ┌────────┐
    │ Pico 1 │   │ Pico 2 │   │ Pico 3 │   │ Pico 4 │
    │ RP2040 │   │ RP2040 │   │ RP2040 │   │ RP2040 │
    │CYW43439│   │CYW43439│   │CYW43439│   │CYW43439│
    │SH1107  │   │SH1107  │   │SH1107  │   │SH1107  │
    │ 64×128 │   │ 64×128 │   │ 64×128 │   │ 64×128 │
    └────────┘   └────────┘   └────────┘   └────────┘
```

## Stack

### Decision: Firmware language
- **Retained**: **TinyGo** (Go 1.24, target `pico-w`, scheduler `tasks`)
- **Discarded**: CircuitPython, C SDK
- **Reason**: Firmware OLED/NATS fonctionnel existant dans `~/Code/go/pico/OLED/` — réutilisation directe. TinyGo est le seul écosystème avec un stack TCP userspace (`lneto`) et driver WiFi (`cyw43439`) assez léger pour RP2040.
- **Impact**: Firmware Pico W

### Decision: Extension Pi language
- **Retained**: **TypeScript** + `@earendil-works/pi-coding-agent`
- **Reason**: L'API d'extension Pi est TypeScript-only.
- **Impact**: Extension Pi

### Decision: NATS client (extension)
- **Retained**: **`nats`** (nats.io — client standard TCP)
- **Discarded**: `nats.ws` (WebSocket), NATS manuel
- **Reason**: Broker local sans WebSocket requis, client standard plus simple. Pas de dépendance binaire native problématique.
- **Impact**: Extension Pi (npm dependency)

## Communication Protocol

### Decision: NATS Topics

| Topic | Direction | Rôle |
|-------|-----------|------|
| `pico.{id}.display` | Extension → Pico | Message texte à afficher |
| `pico.{id}.status` | Pico → Extension | Heartbeat + état (idle/assigned/error) |
| `pico.discovery` | Extension → broadcast | Ping pour découvrir les Pico connectés |

### Decision: Message Format

**Display** (`pico.{id}.display`):
```json
{"type":"display","sessionId":"abc123","text":"...","action":"show|clear|sleep|wake","maxChars":120}
```

**Status** (`pico.{id}.status`):
```json
{"type":"status","picoId":"pico-01","state":"idle|assigned|error","sessionId":null,"wifiRssi":-45,"uptime":3600}
```

**Discovery** (`pico.discovery`):
```json
{"type":"discovery","action":"ping"}
```

### Decision: Session → Pico mapping
- **Retained**: **Extension-side registry** — `Map<sessionId, picoId>` en mémoire dans l'extension Pi
- **Discarded**: Mapping dans le firmware Pico (pas de vue globale)
- **Reason**: L'extension est l'orchestrateur central, les Pico sont des terminaux passifs sans état.
- **Impact**: Extension Pi

## Protocol Flows

### Discovery & assignation (US1, US4)

```
Extension Pi                    NATS Broker                    Pico W
    │                               │                            │
    │  PUB pico.discovery           │                            │
    │──────────────────────────────►│  (broadcast) ─────────────►│ state=idle
    │                               │◄─ PUB pico.{id}.status ────│
    │  construit pool[idlePicos]    │                            │
    │                               │                            │
    │  session_start hook           │                            │
    │  → choisit 1er idle Pico      │                            │
    │  → Map[sessionId]=picoId      │                            │
    │  PUB pico.{id}.display        │                            │
    │  {"action":"show","text":     │                            │
    │   "Session prête"}            │───────────────────────────►│ state=assigned
    │                               │◄─ PUB pico.{id}.status ────│
```

### Update display (US2)

```
Extension Pi                    NATS Broker                    Pico W
    │                               │                            │
    │  turn_start / turn_end hook   │                            │
    │  → rate-limit 1/30s           │                            │
    │  → génère message via LLM     │                            │
    │  PUB pico.01.display          │                            │
    │  {"action":"show",            │                            │
    │   "text":"Je réfléchis..."}   │───────────────────────────►│ flush + render
```

### Session end (US3)

```
Extension Pi                    NATS Broker                    Pico W
    │                               │                            │
    │  session_shutdown hook        │                            │
    │  PUB pico.01.display          │                            │
    │  {"action":"sleep",           │                            │
    │   "text":"Session terminée"}  │───────────────────────────►│ display OFF
    │                               │◄─ PUB status state=idle ───│
    │  → libère Map[sessionId]      │                            │
```

### Heartbeat & timeout

```
Pico W (toutes les 30s)              NATS Broker
    │  PUB pico.01.status                │
    │  {"state":"assigned",...}          │
    │───────────────────────────────────►│

Si pas de display depuis 60s → Pico affiche "En attente..."
Si pas de heartbeat depuis 90s → Extension marque Pico offline, réassigne si besoin
```

## Auth & Security

**N/A — projet local uniquement.**

- Pas d'authentification, pas de chiffrement, pas de CORS/CSRF
- WiFi password hardcodé dans firmware → exclu du repo via config file séparé

## LLM Integration

### Decision: Prompt side-channel (Option A)

- **Retained**: **Injection dans le system prompt Pi** via `before_agent_start`
- **Discarded**: Appels LLM séparés (pas d'API dédiée accessible depuis une extension Pi)
- **Reason**: L'extension modifie le system prompt pour demander un bloc `<PICO>...</PICO>` en fin de réponse. `message_end` parse et extrait le bloc, le publie sur NATS, et le strip de la réponse affichée.
- **Impact**: Extension Pi (`before_agent_start`, `message_end`), format PICO dans les prompts

### Mechanism

1. `before_agent_start` injecte : `Include at end: <PICO>status in French, ≤120 chars, tone: {personality}</PICO>`
2. `message_end` parse `<PICO>...</PICO>`, publie sur NATS, strip du message affiché
3. Personnalité par session dans `config.json` :
```json
{"sessions":{"default":"neutre","project-x":"parle-moi en Rick Sanchez"}}
```
4. Rate-limit: skip si <30s depuis dernier message Pico (stocké en mémoire)

## Deployment

### Decision: NATS server
- **Retained**: **`nats-server`** via Homebrew, lancé manuellement avant Pi
- **Discarded**: Docker (overkill pour usage local permanent)
- **Reason**: Binaire standalone 20MB, zero-config.

### Decision: Firmware flashing
- **Retained**: **Flash USB manuel** — 4 compilations `tinygo flash -target=pico-w -scheduler=tasks`, une par Pico avec ID hardcodé (`pico-01` à `pico-04`)
- **Discarded**: OTA updates (complexité inutile)

### Decision: Extension deployment
- **Retained**: Fichier unique `~/.pi/agent/extensions/pico-nats/index.ts` + `config.json`, chargé automatiquement par Pi
- **Impact**: Installation = copie de fichiers, pas de build step

### Decision: Pico identity
- **Retained**: **ID hardcodé** dans chaque firmware — `const picoID = "pico-01"`
- **Reason**: Simple, déterministe, pas besoin de flash EEPROM ou UUID runtime. 4 builds avec IDs différents.
- **Impact**: Build process (Makefile ou script bash)

## Technical Risks

| # | Risque | Sévérité | Mitigation |
|---|--------|----------|------------|
| R1 | **WiFi instable** Pico W — déconnexions intermittentes | Medium | Reconnect loop NATS déjà en place dans le firmware OLED. Ajouter retry WiFi avec backoff exponentiel. |
| R2 | **4 Pico simultanés** — congestion WiFi | Low | 4 devices TCP légers (heartbeat ~100 bytes/30s). Test empirique suffit. |
| R3 | **GP12 conflit SPI1** — boot sequence mal ordonnée = écran muet | High | Séquence validée dans `OLED/main.go`. Ne pas altérer sans test hardware physique. |
| R4 | **Prompt side-channel fragile** — LLM peut oublier le bloc PICO | Medium | Ajouter un fallback `agent_end` : si pas de bloc `<PICO>` dans la réponse, générer un message par défaut basé sur les événements (`turn_start`, `turn_end`, `tool_call`). |
| R5 | **Extension Pi crash** — Pico freeze sans message | Medium | Heartbeat Pico 30s + timeout 60s → affichage "En attente…". Extension avec `try/catch` global. |
| R6 | **OLED burn-in** — texte statique prolongé | Low | Messages courts + changements fréquents. Scroll auto 2s déjà intégré au firmware OLED. |
| R7 | **Découverte réseau** — IP du broker NATS changée | Medium | IP fixe dans le firmware. Évolutif : le topic `pico.discovery` peut transporter l'IP du broker. |
| R8 | **NATS broker down** — aucune communication | Medium | Reconnect loop côté Pico (déjà présent) + côté extension. Démarrer le broker avant Pi. |
| R9 | **Rate-limit LLM** — trop de messages = coût API | Low | 1 message max / 30s / session. Avec 4 sessions actives, ~480 appels/jour à ~20 tokens = ~9600 tokens/jour. Négligeable. |


