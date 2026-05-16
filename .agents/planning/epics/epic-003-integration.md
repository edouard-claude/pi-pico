---
epicId: epic-003
title: Integration & Deployment
status: planned
---

# Epic 003 — Integration & Deployment

## Business objective

Assembler tous les composants : installer le broker NATS, flasher les 4 Pico, déployer l'extension Pi, et tester le système complet avec 4 sessions parallèles.

## Delivered value

Édouard lance `nats-server`, branche ses 4 Pico, démarre Pi avec l'extension, et voit ses sessions prendre vie sur les écrans.

## Stories

### story-003-01 — NATS broker setup & documentation

**Description**: En tant qu'utilisateur, je veux une procédure claire pour installer et démarrer le broker NATS sur ma machine, pour que le hub de communication soit prêt avant de lancer Pi.

**Acceptance criteria (BDD)**:
- Given un Mac avec Homebrew, when j'exécute `brew install nats-server`, then `nats-server` est installé et accessible dans le PATH
- Given `nats-server` installé, when j'exécute `nats-server -p 4222`, then le broker écoute sur `localhost:4222` et accepte les connexions
- Given le broker qui tourne, when je teste avec `nats pub pico.test "hello"`, then un subscriber reçoit le message
- Given un `README.md` à la racine du projet, when je le lis, then il contient les sections : Prérequis, Installation, Démarrage, Flash des Pico, Test

**Affected components**:
- `README.md` : documentation complète du setup
- Pas de code — pure configuration/documentation

**Dependencies**: none

**Size**: S (1 jour)

**Technical notes**:
- Contenu minimal du README : prérequis (Go 1.24, TinyGo, Node.js, nats-server, Pi), instructions pas-à-pas, troubleshooting.
- Inclure la commande de test NATS : `nats sub "pico.>"` dans un terminal + `nats pub pico.test "hello"` dans un autre.

---

### story-003-02 — Firmware flashing script & WiFi config

**Description**: En tant qu'utilisateur, je veux un script qui compile et flashe les 4 Pico avec leurs IDs respectifs, et un fichier de config WiFi séparé (exclu du repo git), pour pouvoir flasher rapidement sans risquer de commiter mes credentials.

**Acceptance criteria (BDD)**:
- Given un `wifi_config.json` à la racine (exclu par `.gitignore`), when je lance `make flash-all`, then les 4 Pico sont compilés avec les credentials WiFi et flashés séquentiellement
- Given un `wifi_config.example.json`, when je le copie en `wifi_config.json` et le remplis, then le build utilise mes credentials sans les exposer dans le code source
- Given un Pico flashé avec `picoID=pico-03`, when il boote et se connecte à NATS, then son heartbeat publie `"picoId":"pico-03"`
- Given 4 Pico branchés en USB (mode bootloader), when `make flash-all` est exécuté, then chaque Pico est flashé avec son ID unique sans intervention manuelle entre chaque flash

**Affected components**:
- `Makefile` : cibles `build`, `flash-pico01`…`flash-pico04`, `flash-all`
- `wifi_config.example.json` : template de config
- `.gitignore` : `wifi_config.json`, `build/`, `*.uf2`
- `main.go` : lecture de `wifi_config.json` ou utilisation de `-ldflags`

**Dependencies**: story-001-04 (build script 4 variants)

**Size**: S (1 jour)

**Technical notes**:
- `wifi_config.json` format :
```json
{ "ssid": "MyWiFi", "password": "secret", "natsHost": "192.168.1.42", "natsPort": 4222 }
```
- Le script lit le JSON et passe les valeurs en `-ldflags`.
- `flash-all` : après chaque flash, sleep 3s pour laisser le Pico rebooter en mode normal, puis demande à l'utilisateur de brancher le suivant.

---

### story-003-03 — End-to-end test: 4 sessions

**Description**: En tant qu'utilisateur, je veux valider que le système complet fonctionne : 4 sessions Pi → 4 Pico qui affichent des messages contextuels, pour confirmer que le gadget est opérationnel.

**Acceptance criteria (BDD)**:
- Given le broker NATS qui tourne, 4 Pico flashés et connectés, et l'extension Pi chargée, when je démarre 4 sessions Pi en parallèle, then chaque Pico s'allume avec un message de bienvenue distinct
- Given 4 sessions actives, when le LLM répond dans chaque session, then chaque Pico reçoit et affiche un message `<PICO>` dans les 30 secondes
- Given 4 sessions actives, when je ferme une session (`/new` ou `Ctrl+C`), then le Pico correspondant affiche "Session terminée" et son écran s'éteint
- Given 3 Pico occupés et 1 idle, when une 4e session démarre, then le Pico idle est assigné automatiquement
- Given 4 Pico tous occupés et une 5e session, when la session démarre, then aucun Pico n'est assigné (log warning) et la session fonctionne normalement sans Pico

**Affected components**:
- Tout le système : firmware, extension, NATS broker
- `test/e2e.sh` (optionnel) : script de test semi-automatisé

**Dependencies**: story-001-01 through story-001-04 (firmware complet), story-002-01 through story-002-05 (extension complète), story-003-01, story-003-02

**Size**: M (2 jours — principalement du test manuel + ajustements)

**Technical notes**:
- Test manuel car dépend du hardware. Pas de CI possible.
- Checklist de test :
  1. Démarrer NATS
  2. Brancher et flasher les 4 Pico
  3. Vérifier les heartbeats (`nats sub "pico.>"`)
  4. Démarrer Pi avec extension
  5. Ouvrir session 1 → vérifier Pico assigné
  6. Envoyer un prompt → vérifier message PICO
  7. Répéter pour sessions 2, 3, 4
  8. Fermer session 2 → vérifier sleep
  9. Ouvrir session 5 → vérifier "no Pico available"
- Documenter les bugs trouvés dans un fichier `BUGS.md`.
