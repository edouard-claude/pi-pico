/**
 * Integration tests for pico-nats extension.
 *
 * Requires a running nats-server on localhost:4222.
 * These tests verify real NATS protocol behavior: connect, publish, subscribe,
 * wildcard matching, and connection lifecycle.
 *
 * Run with: npx vitest run nats.integration.test.ts
 */

import { describe, it, expect, beforeAll, afterAll, beforeEach, afterEach, vi } from "vitest";
import { createNatsClient, NatsClient } from "./nats";

// Start / stop nats-server for the test suite
let natsServerProcess: { kill: (signal: string) => void; stdout?: any; stderr?: any } | null = null;
const NATS_PORT = 14222; // use non-default port to avoid conflicts

function getClient(): NatsClient {
  return createNatsClient({ servers: `localhost:${NATS_PORT}`, timeout: 3000 });
}

// Helper: poll until isConnected() returns expected value, or timeout
async function waitForConnection(
  client: NatsClient,
  expected: boolean,
  timeoutMs = 10000,
): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (client.isConnected() === expected) return;
    await new Promise((r) => setTimeout(r, 100));
  }
  throw new Error(
    `isConnected() did not become ${expected} within ${timeoutMs}ms`,
  );
}

describe("NatsClient integration (real nats-server)", () => {
  let client: NatsClient;

  // -----------------------------------------------------------------------
  // Suite setup: spawn nats-server
  // -----------------------------------------------------------------------
  beforeAll(async () => {
    // Start nats-server in background
    const { spawn } = await import("node:child_process");
    natsServerProcess = spawn("nats-server", ["-p", String(NATS_PORT)], {
      stdio: ["ignore", "pipe", "pipe"],
    });

    // Give the server time to start
    await new Promise((resolve, reject) => {
      const timeout = setTimeout(() => reject(new Error("nats-server start timeout")), 10000);

      if (natsServerProcess?.stdout) {
        natsServerProcess.stdout.on("data", (data: Buffer) => {
          const text = data.toString();
          if (text.includes("Server is ready")) {
            clearTimeout(timeout);
            resolve(undefined);
          }
        });
      }

      if (natsServerProcess?.stderr) {
        natsServerProcess.stderr.on("data", (data: Buffer) => {
          const text = data.toString();
          // nats-server v2+ prints "Server is ready" to stdout
          if (text.includes("Server is ready")) {
            clearTimeout(timeout);
            resolve(undefined);
          }
          // Fallback: if we see the port in use, the server is likely already running
          if (text.includes("listen")) {
            clearTimeout(timeout);
            resolve(undefined);
          }
        });
      }

      // Fallback: after 2 seconds, assume server is ready
      setTimeout(() => {
        clearTimeout(timeout);
        resolve(undefined);
      }, 2000);
    });
  }, 15000);

  afterAll(async () => {
    // Clean up
    if (client) {
      try {
        await client.close();
      } catch {
        /* ignore */
      }
    }
    if (natsServerProcess) {
      natsServerProcess.kill("SIGTERM");
      natsServerProcess = null;
    }
    // Give the server time to shutdown
    await new Promise((r) => setTimeout(r, 500));
  });

  // -----------------------------------------------------------------------
  beforeEach(async () => {
    client = getClient();
  });

  afterEach(async () => {
    try {
      await client.close();
    } catch {
      /* ignore */
    }
    client = null as unknown as NatsClient;
  });

  // -----------------------------------------------------------------------
  // Tests
  // -----------------------------------------------------------------------

  it("connects to a running nats-server within 5s", async () => {
    await expect(client.connect()).resolves.toBeUndefined();
    expect(client.isConnected()).toBe(true);
  }, 10000);

  it("publishes and receives on the same topic", async () => {
    await client.connect();

    const received: unknown[] = [];
    const unsub = client.subscribe("pico.test.echo", (_subj, data) => {
      received.push(data);
    });

    // Give subscription time to register
    await new Promise((r) => setTimeout(r, 200));

    client.publish("pico.test.echo", { hello: "world" });

    // Wait for message delivery
    await new Promise((r) => setTimeout(r, 500));

    expect(received).toHaveLength(1);
    expect(received[0]).toEqual({ hello: "world" });

    unsub();
  }, 10000);

  it("supports wildcard subscriptions with pico.>", async () => {
    await client.connect();

    const received: Array<{ subject: string; data: unknown }> = [];
    const unsub = client.subscribe("pico.>", (subject, data) => {
      received.push({ subject, data });
    });

    await new Promise((r) => setTimeout(r, 200));

    client.publish("pico.01.status", { status: "online", uptime: 42 });
    client.publish("pico.02.display", { text: "Hello" });
    client.publish("pico.discovery", { action: "ping" });

    await new Promise((r) => setTimeout(r, 500));

    expect(received).toHaveLength(3);
    expect(received.map((r) => r.subject)).toEqual([
      "pico.01.status",
      "pico.02.display",
      "pico.discovery",
    ]);

    unsub();
  }, 10000);

  it("closes gracefully and isConnected returns false", async () => {
    await client.connect();
    expect(client.isConnected()).toBe(true);

    await client.close();
    expect(client.isConnected()).toBe(false);
  }, 10000);

  it("handles reconnect when nats-server restarts", async () => {
    // Create new server on a different port for this test
    const reconnectPort = 15222;
    const { spawn } = await import("node:child_process");
    const reconnectServer = spawn("nats-server", ["-p", String(reconnectPort)], {
      stdio: "ignore",
    });

    // Wait for server to start
    await new Promise((r) => setTimeout(r, 2000));

    const reconnectClient = createNatsClient({
      servers: `localhost:${reconnectPort}`,
      reconnect: true,
      maxReconnectAttempts: -1,
      reconnectTimeWait: 500,
      timeout: 3000,
    });

    await reconnectClient.connect();
    expect(reconnectClient.isConnected()).toBe(true);

    // Kill the server
    reconnectServer.kill("SIGTERM");

    // Connection should be lost — wait for status loop to emit "disconnect"
    await waitForConnection(reconnectClient, false, 10000);
    expect(reconnectClient.isConnected()).toBe(false);

    // Restart the server
    const reconnectServer2 = spawn("nats-server", ["-p", String(reconnectPort)], {
      stdio: "ignore",
    });

    // Client should reconnect — status loop emits "reconnect"
    await waitForConnection(reconnectClient, true, 15000);
    expect(reconnectClient.isConnected()).toBe(true);

    // Cleanup
    reconnectServer2.kill("SIGTERM");
    try {
      await reconnectClient.close();
    } catch {
      /* ignore */
    }
  }, 20000);

  it("handles missing broker at startup without blocking", async () => {
    // Create a client pointing to a port with no server
    const offlineClient = createNatsClient({
      servers: "localhost:19999",
      timeout: 1000,
      maxReconnectAttempts: 0,
    });

    // This should resolve (not throw) even though no server is running
    await expect(offlineClient.connect()).resolves.toBeUndefined();
    expect(offlineClient.isConnected()).toBe(false);
  }, 10000);
});
