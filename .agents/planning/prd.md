---
status: ready
stepsCompleted: [1, 2, 3, 4, 5, 6, 7, 8]
lastUpdated: 2026-05-16
---

# PRD — Pi × NATS × Pico Companion

> Personal gadget — YOLO project

## Executive Summary

Extension TypeScript pour Pi qui capture les hooks de session et pousse, via un broker NATS local, des messages contextuels générés par le LLM vers 4 Raspberry Pi Pico W équipés d'écrans SH1107 OLED (64×128). Chaque Pico affiche un résumé vivant de la session Pi qu'il représente. Pur gadget de satisfaction hacker.

## Problem

Édouard possède 4 Raspberry Pi Pico W + écrans Waveshare Pico-OLED-1.3 (SH1107) inutilisés. Il passe ses journées à coder dans Pi avec jusqu'à 4 sessions ouvertes en parallèle, gérées comme de simples onglets terminal.

Aujourd'hui, rien ne matérialise physiquement ces sessions : elles sont des onglets abstraits sans présence. Le besoin est purement qualitatif — donner une présence tangible, presque "vivante", à chaque session active. Un compagnon de bureau qui clignote, écrit, réagit. Un tamagotchi pour sessions de code.

### Statu quo
- Sessions Pi = onglets terminal, zéro feedback matériel
- 4 Pico W + OLED dans un tiroir, inutilisés depuis leur achat
- Aucun pont entre l'outil de code (Pi) et le hardware de bureau

### Why now
Le matos est là, inutilisé. Projet perso YOLO — pas de deadline, pas de pression externe.

### Cost of inaction
Le matos reste dans le tiroir. Aucun coût business — juste des Pico tristes.

## Users & User Stories

### Personas

- **Primary** — Édouard, hacker, 4 Pico W + OLED sur son bureau, utilise Pi quotidiennement avec sessions parallèles.
- **Secondary** — aucun.

### User Stories

| # | Story | Priority |
|---|-------|----------|
| US1 | En tant qu'Édouard, je veux qu'au démarrage d'une session Pi, un Pico libre s'allume et affiche un message contextuel adapté à l'état de la session (vierge → message de bienvenue ; en cours → résumé de l'existant), pour avoir un indicateur vivant au premier coup d'œil. | P1 |
| US2 | En tant qu'Édouard, je veux que le Pico reçoive des mises à jour périodiques déclenchées par les événements de thinking du LLM (début/fin de réflexion, conclusion), pour que l'écran reste dynamique et réactif au fil de la session. | P1 |
| US3 | En tant qu'Édouard, je veux qu'à la fermeture de la session Pi, le Pico affiche un message de clôture puis se mette en veille (display off), pour libérer visuellement l'espace et indiquer que la session est terminée. | P1 |
| US4 | En tant qu'Édouard, je veux que les 4 Pico puissent être alloués dynamiquement aux sessions (premier Pico libre prend la première session), avec une option de swap si une 5e session demande un écran et que les 4 sont occupés, pour garder le mapping flexible. | P2 |
| US5 | En tant qu'Édouard, je veux pouvoir configurer un prompt de personnalité par session (ex. « parle-moi en Rick Sanchez ») qui influence le ton des messages affichés, pour que chaque Pico ait sa propre identité stylistique. | P2 |
| US6 | En tant qu'Édouard, je veux que les boutons physiques du Pico (KEY0, KEY1) soient inutilisés dans cette v1 — l'interaction est exclusivement pilotée par Pi, pour rester simple et éviter toute complexité hardware inutile. | — |

## Success Metrics

Ce projet étant un gadget personnel, les métriques sont qualitatives et binaires.

| Métrique | Cible | Mesure |
|----------|-------|--------|
| **Satisfaction** | « C'est cool, ça vit sur mon bureau » | Subjective — sentiment utilisateur |
| **Latence** | Message affiché < 30s après hook Pi | Mesure bout-en-bout : Pi hook → NATS → Pico → flush |
| **Stabilité** | 1 Pico tient une session de 2h sans reboot/crash | Test réel sur une session longue |
| **Complétude** | 4/4 Pico fonctionnels simultanément | Stress test 4 sessions parallèles |
| **Personnalité** | Le LLM produit des messages cohérents avec le prompt de personnalité configuré | Inspection manuelle des messages |

### Définition de « succès » v1

Les 4 Pico branchés, connectés au WiFi, reçoivent et affichent des messages contextuels poussés par Pi. Édouard les regarde et se dit *« ça valait le coup »*.

## Scope

### IN (v1)

| Feature | Détail | US |
|---------|--------|----|
| **Extension Pi (TypeScript)** | Hook dans l'API d'extension Pi, capture les événements de session (start, thinking, stop) | US1, US2, US3 |
| **Firmware Pico W (TinyGo)** | Driver SH1107, client NATS over WiFi, rendu texte sur OLED 64×128 | US1, US2, US3 |
| **Broker NATS local** | Instance NATS sur la machine hôte, topics par session | US1, US2, US3, US4 |
| **Message contextuel LLM** | Prompt fixe + personnalité configurable par session, LLM produit ≤120 caractères | US2, US5 |
| **Mapping dynamique** | Premier Pico libre prend la première session ; swap possible si 5e session et 4 Pico occupés | US4 |
| **Personnalité par session** | Prompt de style par session (ex. « parle-moi en Rick Sanchez ») influençant le ton | US5 |
| **Veille automatique** | Display OFF quand la session se termine, Pico en attente de réassignation | US3 |

### OUT (explicit)

- **Pas de persistence** — extinction Pico = message perdu
- **Pas de multi-utilisateur, pas d'auth** — usage local uniquement
- **Pas de dashboard web, pas d'historique**
- **Pas d'interaction physique** — boutons KEY0/KEY1 inutilisés (US6)
- **Pas de mapping fixe** Pico↔session
- **Pas d'autre écran** que SH1107 64×128
- **Pas de scrolling animé** ou UI complexe

### Phasing

Version unique. Pas de release planning — projet one-shot.

## Constraints & Dependencies

### Technical Constraints

| Contrainte | Détail |
|-----------|--------|
| **Go / TinyGo** | Go 1.24 (pas 1.25), TinyGo avec scheduler `tasks`, target `pico-w` |
| **WiFi Pico W** | Chip CYW43439, driver `soypat/cyw43439`, stack TCP userspace `soypat/lneto` |
| **NATS firmware** | Proto NATS texte implémenté à la main (CONNECT/SUB/PUB/PONG) — pas le client `nats.go` (trop lourd pour microcontrôleur) |
| **SPI OLED** | Mode 0, 4 MHz, GP12 conflit SDI → reset hardware avant SPI.Configure, SDI redirigé vers GP28 |
| **Affichage** | 64×128 monochrome, police 5×7 (ASCII 32-127 + accents français), 21 caractères par ligne |
| **Mémoire Pico** | 264KB SRAM, framebuffer 1KB, stack TCP/NATS ~20KB, reste pour logique |
| **Extension Pi** | TypeScript, API `@earendil-works/pi-coding-agent`, hooks session/turn/message |
| **NATS broker** | Instance locale sur machine hôte, pas de clustering |

### Dependencies (firmware — déjà validées sur `OLED/`)

| Package | Rôle |
|---------|------|
| `github.com/soypat/cyw43439` | Driver WiFi CYW43439 |
| `github.com/soypat/cyw43439/examples/cywnet` | Helper WiFi + Stack + DHCP |
| `github.com/soypat/lneto/tcp` | TCP userspace (implémente `net.Conn`) |
| `github.com/soypat/lneto/x/xnet` | Stack réseau async + retrying |

### Dependencies (extension Pi)

| Package | Rôle |
|---------|------|
| `@earendil-works/pi-coding-agent` | Extension types, hooks, sessionManager |
| `nats` (npm) ou `nats.ws` | Client NATS Node.js |

### External Dependencies

- **Pi hooks** : `turn_start`, `turn_end`, `message_end`, `session_start`, `session_shutdown` — déjà disponibles dans l'API d'extension
- **NATS server** : doit tourner localement (`nats-server` ou Docker)
- **WiFi local** : le Pico W joint le même réseau que la machine hôte

### Business Constraints

Aucune. Projet YOLO, pas de deadline, pas de budget, pas de compliance.

## Non-goals

- Ne pas en faire un produit distribué ou packagé
- Ne pas gérer plus de 4 Pico
- Ne pas faire de scrolling animé ou d'UI complexe (pas de bitmap, pas de sprite)
- Ne pas supporter d'autre écran que le SH1107 64×128
- Ne pas utiliser les boutons du Pico (KEY0/KEY1) — l'interaction est exclusivement pilotée par Pi
- Ne pas persister les messages (pas de SD card, pas d'EEPROM)
- Ne pas gérer l'authentification, le multi-utilisateur, ou le chiffrement
- Ne pas interfacer avec d'autres outils que Pi (pas de Slack, pas de CI/CD)

## Risks & Mitigations

| # | Risque | Sévérité | Mitigation |
|---|--------|----------|------------|
| R1 | **WiFi instable** sur Pico W — déconnexions intermittentes | Medium | Le firmware existant a déjà une boucle de reconnexion NATS automatique. Ajouter un retry WiFi avec backoff. |
| R2 | **4 Pico simultanés** — congestion WiFi ou limite routeur | Low | 4 devices TCP légers (pas de streaming vidéo). Tester empiriquement. |
| R3 | **GP12 conflit SPI1** — si boot sequence mal ordonnée, écran muet | High | La séquence validée dans le projet `OLED/` existe déjà. Ne pas la modifier sans test hardware. |
| R4 | **Coût API LLM** — appeler le LLM pour chaque événement de session | Medium | Rate-limit à max 1 message / 30s par session. Le LLM de Pi tourne déjà de toute façon. |
| R5 | **Extension Pi crash** — si l'extension plante, les Pico n'ont plus de messages et freeze | Medium | Les Pico affichent un message de timeout « en attente » après 60s sans message. Extension Pi avec `try/catch` global. |
| R6 | **OLED burn-in** — texte statique prolongé dégrade l'écran | Low | Messages courts + changements fréquents. Scroll auto déjà présent dans le firmware OLED. |
| R7 | **Go 1.24 vs spec** — la spec `tinygo-sh1107-spec.md` dit Go 1.25, le code existant utilise Go 1.24 | Low | Le `go.mod` du projet `OLED/` a `go 1.24.3`. Suivre la réalité du code, pas la spec. |
| R8 | **Découverte réseau** — le Pico W doit trouver l'IP du broker NATS sur le réseau local | Medium | IP fixe du broker en constante firmware. Évolutif vers mDNS si besoin. |
