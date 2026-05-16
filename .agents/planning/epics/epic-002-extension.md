---
epicId: epic-002
title: Extension Pi NATS
status: planned
---

# Epic 002 — Extension Pi NATS

## Business objective

Créer l'extension TypeScript qui orchestre le système : elle connecte Pi au broker NATS, découvre les Pico disponibles, injecte des messages Pico dans le flux LLM via le prompt side-channel, et maintient le mapping session↔Pico.

## Delivered value

Quand Édouard démarre une session Pi, un Pico s'allume automatiquement et affiche des messages contextuels générés par le LLM de la session, jusqu'à la fermeture de la session.

## Stories

### story-002-01 — NATS client setup & health

**Description**: En tant que développeur, je veux que l'extension Pi se connecte au broker NATS local et publie/souscrive aux topics définis dans l'architecture, pour établir la communication entre Pi et les Pico.

**Acceptance criteria (BDD)**:
- Given un broker NATS qui tourne sur `localhost:4222`, when l'extension Pi est chargée, then la connexion NATS est établie avec le client `nats`
- Given une connexion NATS établie, when l'extension publie sur `pico.discovery`, then le message est reçu par tous les Pico abonnés
- Given une connexion NATS établie, when un Pico publie sur `pico.01.status`, then l'extension reçoit et parse le message
- Given le broker NATS qui redémarre, when la connexion est perdue, then l'extension retente la connexion avec backoff exponentiel (1s, 2s, 4s, max 30s)
- Given aucun broker NATS au démarrage, when l'extension se charge, then elle log un warning et retente périodiquement sans bloquer Pi

**Affected components**:
- `~/.pi/agent/extensions/pico-nats/index.ts` : initialisation NATS, handlers subscribe/publish
- `~/.pi/agent/extensions/pico-nats/nats.ts` : module dédié NATS (connexion, reconnect, pub/sub wrappers)
- `package.json` : dépendance `nats`

**Dependencies**: none

**Size**: M (2 jours)

**Technical notes**:
- Client `nats` s'utilise ainsi :
```typescript
import { connect } from "nats";
const nc = await connect({ servers: "localhost:4222" });
nc.publish("pico.discovery", JSON.stringify({ type: "discovery", action: "ping" }));
const sub = nc.subscribe("pico.>");
for await (const m of sub) { /* handle */ }
```
- L'extension étant async factory, l'init NATS se fait dans le `default export async function(pi)`.
- Reconnect : `nats` a un reconnect intégré (`reconnect: true, maxReconnectAttempts: -1`). Vérifier qu'il fonctionne sans bloquer.

---

### story-002-02 — Session registry & Pico discovery

**Description**: En tant que développeur, je veux que l'extension maintienne un registre `Map<sessionId, picoId>` et découvre les Pico disponibles via le topic `pico.discovery`, pour allouer dynamiquement les sessions aux Pico libres.

**Acceptance criteria (BDD)**:
- Given 4 Pico connectés publiant leur status "idle", when l'extension publie `pico.discovery` ping, then elle collecte les réponses et construit un `pool` de Pico disponibles
- Given une nouvelle session Pi (`session_start`), when au moins un Pico est idle, then la session est assignée au premier Pico idle et le registre est mis à jour
- Given 4 Pico tous "assigned" et une 5e session qui démarre, when aucun Pico n'est idle, then l'extension log "no Pico available" et la session démarre sans Pico
- Given une session déjà assignée au Pico `pico-01`, when le Pico `pico-01` perd son heartbeat (>90s), then l'extension le marque "offline" et le retire du registre
- Given un Pico marqué "offline", when il republie un heartbeat, then il est remis dans le pool "idle"

**Affected components**:
- `~/.pi/agent/extensions/pico-nats/registry.ts` : module `SessionRegistry` (Map, pool, assign, release)
- `~/.pi/agent/extensions/pico-nats/index.ts` : handlers `session_start`, heartbeat monitoring

**Dependencies**: story-002-01 (NATS client, subscribe `pico.>.status`)

**Size**: M (2 jours)

**Technical notes**:
- `SessionRegistry` class :
```typescript
class SessionRegistry {
  private sessions = new Map<string, string>(); // sessionId → picoId
  private picos = new Map<string, PicoState>();  // picoId → { state, sessionId, lastHeartbeat }
  
  getAvailablePico(): string | null { /* first idle */ }
  assign(sessionId: string, picoId: string): void { /* ... */ }
  release(sessionId: string): void { /* ... */ }
  checkHeartbeats(now: number, timeout: number): string[] { /* offline picos */ }
}
```
- Heartbeat check : `setInterval` toutes les 10s, vérifie les picos sans heartbeat depuis >90s.
- Le sessionId = `ctx.sessionManager.getSessionFile()` (chemin du fichier session).

---

### story-002-03 — LLM side-channel injection

**Description**: En tant qu'utilisateur, je veux que l'extension injecte une instruction PICO dans le system prompt de Pi, pour que le LLM génère automatiquement un message à afficher sur le Pico à chaque réponse.

**Acceptance criteria (BDD)**:
- Given une session Pi active avec un Pico assigné, when le hook `before_agent_start` est déclenché, then le system prompt est augmenté avec : `"At the end of your response, include <PICO>a short status in French, ≤120 characters, tone: {personality}</PICO>"`
- Given un LLM qui répond avec un bloc `<PICO>Je cherche les fichiers…</PICO>`, when `message_end` est déclenché, then le bloc est extrait, publié sur NATS `pico.{id}.display`, et retiré du message affiché
- Given une réponse LLM sans bloc `<PICO>`, when `message_end` est déclenché, then l'extension ne fait rien (pas de message Pico)
- Given la personnalité "Rick Sanchez" configurée pour la session, when le system prompt est injecté, then le bloc `tone: {personality}` contient "Rick Sanchez"
- Given aucune session assignée à un Pico, when `before_agent_start` est déclenché, then le prompt PICO n'est PAS injecté

**Affected components**:
- `~/.pi/agent/extensions/pico-nats/index.ts` : handlers `before_agent_start`, `message_end`
- `~/.pi/agent/extensions/pico-nats/llm.ts` : module LLM (extractPicoBlock, injectPicoPrompt, stripPicoBlock)

**Dependencies**: story-002-01 (NATS publish), story-002-02 (registry → savoir si session a un Pico)

**Size**: M (2 jours)

**Technical notes**:
- `before_agent_start` retourne `{ systemPrompt: event.systemPrompt + picoInstruction }`.
- Extraction regex : `/<PICO>(.*?)<\/PICO>/s`.
- Strip : `message.content.replace(/<PICO>.*?<\/PICO>/s, '')` avant de retourner dans `message_end`.
- La personnalité est lue depuis `config.json` (chargé au startup de l'extension).

---

### story-002-04 — Rate limiting & fallback messages

**Description**: En tant que développeur, je veux limiter les messages Pico à 1 par 30 secondes par session et fournir un fallback si le LLM n'a pas produit de bloc PICO depuis trop longtemps, pour éviter le spam et les écrans figés.

**Acceptance criteria (BDD)**:
- Given un dernier message Pico envoyé il y a 10 secondes, when `message_end` contient un bloc `<PICO>`, then le message est ignoré (skip, log debug)
- Given un dernier message Pico envoyé il y a 35 secondes, when `message_end` contient un bloc `<PICO>`, then le message est publié normalement
- Given aucun message Pico depuis 120 secondes (2x le timeout Pico de 60s), when `agent_end` est déclenché, then un message fallback est généré sans LLM : basé sur le dernier événement (`"Thinking..."`, `"Running tool: bash"`, `"Done"`) et publié
- Given la personnalité configurée, when le fallback est généré, then le préfixe de personnalité est inclus (ex. "*Rick mode* — Thinking…")

**Affected components**:
- `~/.pi/agent/extensions/pico-nats/index.ts` : handler `agent_end` pour fallback
- `~/.pi/agent/extensions/pico-nats/llm.ts` : rate-limit state + fallback generator

**Dependencies**: story-002-03 (LLM side-channel, extraction PICO)

**Size**: S (1 jour)

**Technical notes**:
- Rate-limit state : `Map<sessionId, lastPicoMessageTime>`.
- Fallback messages basés sur le dernier event hook capturé : `turn_start` → "Réflexion en cours…", `tool_call` → "Exécution de bash…", `agent_end` → "Prêt.".
- Fallback seulement si session a un Pico assigné.

---

### story-002-05 — Session lifecycle hooks

**Description**: En tant qu'utilisateur, je veux que les Pico réagissent au cycle de vie des sessions Pi : affichage d'un message de bienvenue au démarrage, message de clôture à l'arrêt, et libération automatique du Pico quand la session se termine.

**Acceptance criteria (BDD)**:
- Given une nouvelle session Pi qui démarre et un Pico idle disponible, when `session_start` est déclenché, then le Pico reçoit `{"action":"show","text":"Session prête — {sessionName}"}` et passe en "assigned"
- Given une session Pi active assignée à `pico-01`, when `session_shutdown` est déclenché, then le Pico reçoit `{"action":"sleep","text":"Session terminée"}` et le registre libère l'association
- Given une session Pi qui resume, when `session_start` avec `reason: "resume"`, then le message de bienvenue inclut "Session reprise"
- Given une session Pi réassignée à un autre Pico (swap US4), when le swap est effectué, then l'ancien Pico passe en sleep et le nouveau reçoit le message de reprise

**Affected components**:
- `~/.pi/agent/extensions/pico-nats/index.ts` : handlers `session_start`, `session_shutdown`
- `~/.pi/agent/extensions/pico-nats/registry.ts` : méthode `swap(sessionId, newPicoId)`

**Dependencies**: story-002-01, story-002-02 (registry, NATS publish)

**Size**: M (2 jours)

**Technical notes**:
- `session_start` : récupérer `event.reason` ("startup", "new", "resume", "fork") pour adapter le message.
- `session_shutdown` : envoyer le sleep AVANT de libérer le registre (pour que le Pico ait le temps d'afficher le message d'au revoir).
- Swap : publier `sleep` sur l'ancien Pico, `show` sur le nouveau, mettre à jour le registre.
- Si pas de Pico dispo au `session_start`, on skip silencieusement — le Pico sera attribué quand un se libère (via heartbeat).
