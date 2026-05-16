# Product Brief — Pi × NATS × Pico Companion

> Personal gadget — validated 2026-05-16

## Executive Summary

Une extension TypeScript pour Pi qui pousse des messages contextuels, générés par le LLM de la session Pi, via NATS vers 4 écrans OLED Raspberry Pi Pico W disposés sur le bureau. Chaque Pico reflète l'état d'une session Pi active. Pur gadget de bureau, zéro utilité critique — satisfaction hacker.

## Problem

Édouard a 4 Raspberry Pi Pico W avec écrans Waveshare Pico-OLED-1.3 (SH1107, 64×128) qui dorment dans un tiroir. Il passe ses journées dans Pi avec plusieurs sessions en parallèle. Aujourd'hui, rien ne matérialise ces sessions dans l'espace physique. Il veut un compagnon tangible qui signale *« hey, la session 3 attend ton retour »*.

**Fréquence :** continue (tant que Pi tourne).
**Sans :** rien — c'est un gadget, pas un besoin. Mais ça manque de vie.

## Users

- **Primary :** Édouard, à son bureau, 4 sessions Pi max simultanées.
- **Secondary :** aucun.
- **Future speculative :** d'autres devs avec leur propre setup Pico — mais hors scope actuel.

## Value Proposition

> *Contextual screen reactions powered by your LLM session.*

Des écrans physiques qui prennent vie en affichant ce que le LLM choisit de dire sur l'état de la session qu'ils représentent.

## Scope

### IN
- **Extension Pi TypeScript** : hook dans les événements de session Pi (démarrage, idle, fin de tâche, attente utilisateur, etc.)
- **Firmware TinyGo pour Pico W** : driver SH1107 + client NATS, WiFi, affichage de messages texte
- **Broker NATS** : tourne sur la machine hôte, connecte l'extension Pi aux Pico
- **Prompt fixe** : le LLM reçoit un prompt standard pour générer un message ≤120 caractères résumant l'état de la session
- **Mapping dynamique** : un Pico prend la première session qui se connecte, pas d'affectation fixe
- **4 Pico W indépendants** en WiFi, chacun avec son écran SH1107

### OUT
- Pas de persistence (messages effacés à l'extinction du Pico)
- Pas de multi-utilisateurs, pas d'auth
- Pas de dashboard web, pas d'historique
- Pas de commandes vocales, pas de rétroaction physique (boutons Pico inutilisés dans cette v1)
- Pas de mapping fixe session↔Pico

## Constraints

| Catégorie | Détail |
|-----------|--------|
| **Hardware** | Raspberry Pi Pico W (RP2040 + WiFi), écran Waveshare Pico-OLED-1.3 (SH1107 64×128) |
| **Langage firmware** | TinyGo 0.40.1, Go 1.25 (pas 1.26) |
| **Langage extension** | TypeScript, API d'extension Pi |
| **Réseau** | WiFi local, broker NATS sur machine hôte |
| **GPIO Pico W** | À vérifier : GP23/24/25/29 utilisés par chip WiFi, les pins OLED (GP8-12, GP15, GP17) doivent rester libres |
| **Affichage** | 64×128 monochrome, police 5×7 → environ 9 caractères par ligne, 18 lignes max |
| **SPI** | Mode 0, 4 MHz, conflit GP12/SPI1 SDI à gérer |
| **Budget** | 0 € (matos déjà possédé) |
| **Deadline** | Aucune (samedi projet perso) |

## Success Metrics

- **Qualitatif :** satisfaction de voir les 4 Pico réagir en temps réel aux sessions Pi
- **Latence acceptable :** message affiché <30s après hook Pi
- **Stabilité :** un Pico qui tourne sans reboot pendant une session de travail (~2h)

## Non-goals

- Ne pas en faire un produit distribué ou packagé
- Ne pas gérer plus de 4 Pico
- Ne pas faire de scrolling animé ou d'UI complexe sur l'écran
- Ne pas supporter d'autre écran que le SH1107 64×128
