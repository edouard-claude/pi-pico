/**
 * Unit tests for index.ts — pico-nats extension entry point.
 *
 * Mocks nats.ts and ExtensionAPI to verify hook registration and lifecycle behavior.
 * Run with: npx vitest run index.test.ts
 */

import { describe, it, expect, beforeEach, vi } from "vitest";

// ---------------------------------------------------------------------------
// Mock ./nats
// ---------------------------------------------------------------------------

const mockNatsClient = {
  connect: vi.fn(),
  publish: vi.fn(),
  subscribe: vi.fn(),
  isConnected: vi.fn(),
  close: vi.fn(),
};

vi.mock("./nats", () => ({
  createNatsClient: vi.fn(() => mockNatsClient),
  getNatsClient: vi.fn(() => mockNatsClient),
}));

// ---------------------------------------------------------------------------
// Mock ExtensionAPI
// ---------------------------------------------------------------------------

import type { ExtensionAPI, ExtensionContext } from "@earendil-works/pi-coding-agent";
import index from "./index";
import { createNatsClient, getNatsClient } from "./nats";

function createMockPi(): {
  pi: ExtensionAPI;
  handlers: Map<string, (...args: any[]) => any>;
  ctx: ExtensionContext;
} {
  const handlers = new Map<string, (...args: any[]) => any>();
  const uiStatuses = new Map<string, string | undefined>();

  const ctx = {
    ui: {
      setStatus: vi.fn((key: string, text: string | undefined) => {
        uiStatuses.set(key, text);
      }),
    },
    hasUI: true,
  } as unknown as ExtensionContext;

  const pi = {
    on: vi.fn((event: string, handler: (...args: any[]) => any) => {
      handlers.set(event, handler);
    }),
    registerTool: vi.fn(),
    registerCommand: vi.fn(),
    registerShortcut: vi.fn(),
    registerFlag: vi.fn(),
    getFlag: vi.fn(),
  } as unknown as ExtensionAPI;

  return { pi, handlers, ctx };
}

describe("pico-nats extension entry point", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNatsClient.connect.mockResolvedValue(undefined);
    mockNatsClient.isConnected.mockReturnValue(true);
    mockNatsClient.close.mockResolvedValue(undefined);
    vi.mocked(createNatsClient).mockReturnValue(mockNatsClient as any);
    vi.mocked(getNatsClient).mockReturnValue(mockNatsClient as any);
  });

  it("exports a default async function", () => {
    expect(typeof index).toBe("function");
  });

  it("creates a NATS client with localhost:4222 on init", async () => {
    const { pi } = createMockPi();
    await index(pi);

    expect(createNatsClient).toHaveBeenCalledWith({ servers: "localhost:4222" });
  });

  it("calls nats.connect() on init (fire-and-forget, non-blocking)", async () => {
    const { pi } = createMockPi();
    await index(pi);

    expect(mockNatsClient.connect).toHaveBeenCalledTimes(1);
  });

  it("registers a session_start handler", async () => {
    const { pi, handlers } = createMockPi();
    await index(pi);

    expect(pi.on).toHaveBeenCalledWith("session_start", expect.any(Function));
    expect(handlers.has("session_start")).toBe(true);
  });

  it("registers a session_shutdown handler", async () => {
    const { pi, handlers } = createMockPi();
    await index(pi);

    expect(pi.on).toHaveBeenCalledWith("session_shutdown", expect.any(Function));
    expect(handlers.has("session_shutdown")).toBe(true);
  });

  it("sets NATS ✓ footer status when connected", async () => {
    const { pi, handlers, ctx } = createMockPi();
    await index(pi);

    mockNatsClient.isConnected.mockReturnValue(true);

    const sessionStartHandler = handlers.get("session_start")!;
    await sessionStartHandler({ type: "session_start", reason: "startup" }, ctx);

    expect(ctx.ui.setStatus).toHaveBeenCalledWith("nats", "NATS ✓");
  });

  it("sets NATS ⚠ footer status when not connected", async () => {
    const { pi, handlers, ctx } = createMockPi();
    await index(pi);

    mockNatsClient.isConnected.mockReturnValue(false);

    const sessionStartHandler = handlers.get("session_start")!;
    await sessionStartHandler({ type: "session_start", reason: "resume" }, ctx);

    expect(ctx.ui.setStatus).toHaveBeenCalledWith("nats", "NATS ⚠");
  });

  it("skips status update when UI is unavailable", async () => {
    const { pi, handlers } = createMockPi();
    const ctx = { ...handlers, ui: { setStatus: vi.fn() }, hasUI: false } as unknown as ExtensionContext;
    await index(pi);

    const sessionStartHandler = handlers.get("session_start")!;
    await sessionStartHandler({ type: "session_start", reason: "startup" }, ctx);

    expect(ctx.ui.setStatus).not.toHaveBeenCalled();
  });

  it("closes the NATS client on session_shutdown", async () => {
    const { pi, handlers } = createMockPi();
    await index(pi);

    const shutdownHandler = handlers.get("session_shutdown")!;
    await shutdownHandler({ type: "session_shutdown", reason: "quit" });

    expect(mockNatsClient.close).toHaveBeenCalledTimes(1);
  });

  it("handles session_shutdown gracefully when NATS is null", async () => {
    // Simulate getNatsClient returning null
    vi.mocked(getNatsClient).mockReturnValue(null);

    const { pi, handlers } = createMockPi();
    await index(pi);

    const shutdownHandler = handlers.get("session_shutdown")!;
    // This should not throw
    await shutdownHandler({ type: "session_shutdown", reason: "reload" });
  });

  it("handles connect failure gracefully without blocking", async () => {
    mockNatsClient.connect.mockRejectedValue(new Error("Connection refused"));

    const { pi } = createMockPi();

    // This should not throw — the connect is fire-and-forget
    await expect(index(pi)).resolves.toBeUndefined();
  });
});
