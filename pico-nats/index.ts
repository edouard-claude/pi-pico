/**
 * pico-nats — Pi extension for NATS-based communication with Pico RP2040 devices.
 *
 * Commands:
 *   /pico <id>        - Plug this session into a Pico OLED (1-4)
 *   /display <text>   - Show text on the plugged Pico
 *   /pico-off         - Unplug from the current Pico
 *   /pico-status      - Show status of all 4 Picos
 *   /pico-clear [id]  - Clear display
 *   /pico-sleep [id]  - Sleep display
 *   /pico-wake [id]   - Wake display
 *
 * Design:
 *   - A session is NOT connected to any Pico by default.
 *   - /pico 1 "plugs" this session into pico-01 — footer status appears.
 *   - /pico-off unplugs — footer hidden.
 */

import type {
  ExtensionAPI,
  ExtensionContext,
  SessionStartEvent,
} from "@earendil-works/pi-coding-agent";
import { createNatsClient, getNatsClient } from "./nats";

export { NatsClient, createNatsClient, getNatsClient } from "./nats";

// ---------------------------------------------------------------------------
// Session-local state
// ---------------------------------------------------------------------------

let currentPicoId: string | null = null; // null = not plugged
let currentSessionId = "";
const MAX_PICOS = 4;

function picoId(num: number): string {
  return `pico-${String(num).padStart(2, "0")}`;
}

// ---------------------------------------------------------------------------
// Status cache (shared across all sessions — refreshed by heartbeats)
// ---------------------------------------------------------------------------

interface PicoStatus {
  picoId: string;
  state: string;
  sessionId: string | null;
  uptime: number;
  wifiRssi: number;
  lastSeen: number;
}

const statusCache: Record<string, PicoStatus> = {};

function fmtUptime(seconds: number): string {
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = Math.floor(seconds % 60);
  if (h > 0) return `${h}h${m}m`;
  if (m > 0) return `${m}m${s}s`;
  return `${s}s`;
}

function connectedClient() {
  const c = getNatsClient();
  return c?.isConnected() ? c : null;
}

// ---------------------------------------------------------------------------
// Extension entry point
// ---------------------------------------------------------------------------

export default async function (pi: ExtensionAPI) {
  // --- NATS client (singleton, shared by all sessions) ---
  const nats = createNatsClient({ servers: "demo.nats.io:4222" });

  // Subscribe to Pico status heartbeats once connected
  nats.connect().then(() => {
    nats.subscribe("pico.*.status", (_subject, data) => {
      const s = data as Record<string, unknown> | null;
      if (s && typeof s.picoId === "string" && typeof s.state === "string") {
        statusCache[s.picoId] = {
          picoId: s.picoId,
          state: s.state,
          sessionId: (s.sessionId as string) ?? null,
          uptime: Number(s.uptime ?? 0),
          wifiRssi: Number(s.wifiRssi ?? 0),
          lastSeen: Date.now(),
        };
      }
    });
  });

  // --- Session start: reset state, hide footer by default ---
  pi.on("session_start", async (_event: SessionStartEvent, ctx: ExtensionContext) => {
    currentPicoId = null;

    // Use session name or short id for display on Pico status bar
    const sessionName = pi.getSessionName();
    const sessionFile = ctx.sessionManager.getSessionFile();
    if (sessionName) {
      currentSessionId = sessionName.slice(0, 16);
    } else if (sessionFile) {
      const base = sessionFile.replace(/^.*[/]/, "").replace(/\.jsonl$/, "");
      currentSessionId = base.slice(-12);
    } else {
      currentSessionId = `pi-${Date.now().toString(36)}`;
    }

    if (ctx.hasUI) {
      ctx.ui.setStatus("nats", undefined);
      ctx.ui.setStatus("pico", undefined);
    }
  });

  // --- Session shutdown: clean NATS ---
  pi.on("session_shutdown", async () => {
    const client = getNatsClient();
    if (client) {
      await client.close();
    }
  });

  // =========================================================================
  // Auto-display agent activity on the plugged Pico
  // =========================================================================

  function sendToPico(text: string) {
    if (!currentPicoId) return;
    const client = connectedClient();
    if (!client) return;
    client.publish(`pico.${currentPicoId}.display`, {
      type: "display",
      action: "show",
      sessionId: currentSessionId,
      text,
    });
  }

  let turnCount = 0;

  pi.on("agent_start", async () => {
    turnCount = 0;
    sendToPico("🤖 Pi thinking…");
  });

  pi.on("turn_start", async () => {
    turnCount++;
  });

  pi.on("tool_execution_start", async (event) => {
    const label = toolLabel(event.toolName);
    sendToPico(`🔧 ${label}\n(turn ${turnCount})`);
  });

  pi.on("agent_end", async () => {
    sendToPico("✓ Done");
  });

  // =========================================================================
  // /pico <id> — Plug this session into a Pico
  // =========================================================================
  pi.registerCommand("pico", {
    description: "Plug this session into a Pico (1-4)",
    async handler(args, ctx) {
      const num = parseInt(args?.trim() ?? "", 10);
      if (isNaN(num) || num < 1 || num > MAX_PICOS) {
        ctx.ui.notify(`Usage: /pico 1-${MAX_PICOS}`, "warning");
        return;
      }

      currentPicoId = picoId(num);

      // Show footer status
      if (ctx.hasUI) {
        const client = getNatsClient();
        const connected = client?.isConnected() ?? false;
        ctx.ui.setStatus("nats", connected ? "NATS ✓" : "NATS ⚠");
        ctx.ui.setStatus("pico", currentPicoId);
      }

      // Show current Pico status if known
      const s = statusCache[currentPicoId];
      if (s && Date.now() - s.lastSeen < 60_000) {
        ctx.ui.notify(
          `${currentPicoId} : ${s.state} | uptime ${fmtUptime(s.uptime)}`,
          "info",
        );
      } else if (!s || Date.now() - s.lastSeen > 120_000) {
        ctx.ui.notify(`${currentPicoId} : hors-ligne ?`, "warning");
      }
    },
  });

  // =========================================================================
  // /pico-off — Unplug from current Pico, hide footer
  // =========================================================================
  pi.registerCommand("pico-off", {
    description: "Unplug this session from the Pico",
    async handler(_args, ctx) {
      if (!currentPicoId) {
        ctx.ui.notify("Aucun Pico branché", "info");
        return;
      }
      const was = currentPicoId;
      currentPicoId = null;
      if (ctx.hasUI) {
        ctx.ui.setStatus("nats", undefined);
        ctx.ui.setStatus("pico", undefined);
      }
      ctx.ui.notify(`Débranché de ${was}`, "info");
    },
  });

  // =========================================================================
  // /display <text>
  // =========================================================================
  pi.registerCommand("display", {
    description: "Show text on the plugged Pico OLED",
    async handler(args, ctx) {
      if (!currentPicoId) {
        ctx.ui.notify("Branche un Pico d'abord : /pico 1-4", "warning");
        return;
      }
      const text = args?.trim();
      if (!text) {
        ctx.ui.notify("Usage: /display <texte>", "warning");
        return;
      }

      const client = connectedClient();
      if (!client) {
        ctx.ui.notify("NATS non connecté", "error");
        return;
      }

      client.publish(`pico.${currentPicoId}.display`, {
        type: "display",
        action: "show",
        sessionId: currentSessionId,
        text,
      });

      const preview = text.length > 40 ? text.slice(0, 40) + "…" : text;
      ctx.ui.notify(`→ ${currentPicoId} : "${preview}"`, "info");
    },
  });

  // =========================================================================
  // /pico-status
  // =========================================================================
  pi.registerCommand("pico-status", {
    description: "Show status of all Pico devices",
    async handler(_args, ctx) {
      const now = Date.now();

      // Ping discovery to refresh
      const client = connectedClient();
      if (client) {
        client.publish("pico.discovery", {
          type: "discovery",
          action: "ping",
        });
      }
      await new Promise((r) => setTimeout(r, 500));

      const lines: string[] = [];
      let online = 0;

      for (let i = 1; i <= MAX_PICOS; i++) {
        const id = picoId(i);
        const s = statusCache[id];

        if (s && now - s.lastSeen < 120_000) {
          online++;
          const marker = id === currentPicoId ? "→" : " ";
          const sid = s.sessionId ?? "-";
          lines.push(
            `${marker} ${id} | ${s.state.padEnd(8)} | uptime ${fmtUptime(s.uptime).padEnd(6)} | session ${sid.slice(0, 8)}`,
          );
        } else {
          const marker = id === currentPicoId ? "→" : " ";
          lines.push(`${marker} ${id} | hors-ligne`);
        }
      }

      if (ctx.hasUI) {
        ctx.ui.setWidget("pico-status", [
          `📟 Picos (${online}/${MAX_PICOS} en ligne)`,
          "",
          ...lines,
        ]);
        // Auto-clear widget after 10s
        setTimeout(() => ctx.ui.setWidget("pico-status", undefined), 10_000);
      }

      ctx.ui.notify(`${online}/${MAX_PICOS} Picos en ligne`, "info");
    },
  });

  // =========================================================================
  // /pico-clear [id]
  // =========================================================================
  pi.registerCommand("pico-clear", {
    description: "Clear a Pico display (default: plugged Pico)",
    async handler(args, ctx) {
      const target = resolveTarget(args);
      if (!target) {
        ctx.ui.notify("Branche un Pico d'abord : /pico 1-4", "warning");
        return;
      }
      const client = connectedClient();
      if (!client) { ctx.ui.notify("NATS non connecté", "error"); return; }

      client.publish(`pico.${target}.display`, {
        type: "display",
        action: "clear",
        sessionId: currentSessionId,
      });
      ctx.ui.notify(`Effacé : ${target}`, "info");
    },
  });

  // =========================================================================
  // /pico-sleep [id]
  // =========================================================================
  pi.registerCommand("pico-sleep", {
    description: "Sleep a Pico display (default: plugged Pico)",
    async handler(args, ctx) {
      const target = resolveTarget(args);
      if (!target) {
        ctx.ui.notify("Branche un Pico d'abord : /pico 1-4", "warning");
        return;
      }
      const client = connectedClient();
      if (!client) { ctx.ui.notify("NATS non connecté", "error"); return; }

      client.publish(`pico.${target}.display`, {
        type: "display",
        action: "sleep",
      });
      ctx.ui.notify(`Sleep : ${target}`, "info");
    },
  });

  // =========================================================================
  // /pico-wake [id]
  // =========================================================================
  pi.registerCommand("pico-wake", {
    description: "Wake a Pico display (default: plugged Pico)",
    async handler(args, ctx) {
      const target = resolveTarget(args);
      if (!target) {
        ctx.ui.notify("Branche un Pico d'abord : /pico 1-4", "warning");
        return;
      }
      const client = connectedClient();
      if (!client) { ctx.ui.notify("NATS non connecté", "error"); return; }

      client.publish(`pico.${target}.display`, {
        type: "display",
        action: "wake",
        sessionId: currentSessionId,
      });
      ctx.ui.notify(`Wake : ${target}`, "info");
    },
  });
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function toolLabel(name: string): string {
  const short: Record<string, string> = {
    bash: "shell",
    read: "read file",
    write: "write file",
    edit: "edit file",
    fetch_url: "browse web",
    browse: "browse",
    gh: "GitHub",
    glab: "GitLab",
    docker: "docker",
    scw: "Scaleway",
    stripe: "Stripe",
  };
  return short[name] ?? name;
}

function resolveTarget(args: string | undefined): string | null {
  const trimmed = args?.trim();
  if (trimmed) {
    const num = parseInt(trimmed, 10);
    if (!isNaN(num) && num >= 1 && num <= MAX_PICOS) return picoId(num);
  }
  return currentPicoId ?? null;
}
