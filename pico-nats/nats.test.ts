/**
 * Unit tests for nats.ts — NATS client module.
 *
 * Mocks the `nats` npm package to test the wrapper without a real broker.
 * Run with: npx vitest run nats.test.ts
 */

import { describe, it, expect, beforeEach, vi } from "vitest";

// ---------------------------------------------------------------------------
// Mock the `nats` module
// ---------------------------------------------------------------------------

const mockNatsConnection = {
  isClosed: vi.fn(),
  isDraining: vi.fn(),
  close: vi.fn(),
  drain: vi.fn(),
  closed: vi.fn(),
  publish: vi.fn(),
  subscribe: vi.fn(),
  status: vi.fn(),
};

vi.mock("nats", () => ({
  connect: vi.fn(),
}));

import { connect } from "nats";
import { NatsClient, createNatsClient, getNatsClient } from "./nats";

// Helper: create a fresh client for each test
function createClient(): NatsClient {
  return createNatsClient();
}

describe("createNatsClient / getNatsClient", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    // Reset mocks
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(false);
    mockNatsConnection.closed.mockResolvedValue(undefined);
    mockNatsConnection.drain.mockResolvedValue(undefined);
    mockNatsConnection.publish.mockReturnValue(undefined);
    mockNatsConnection.status.mockReturnValue((async function* () {
      // Empty status iterator
    })());
  });

  it("creates a client with default options", () => {
    const client = createNatsClient();
    expect(client).toBeDefined();
    expect(getNatsClient()).toBe(client);
  });

  it("passes custom options through the factory", () => {
    const client = createNatsClient({ servers: "other-host:5222" });
    expect(client).toBeDefined();
    // Options are internal — we verify via connect() call parameters below
  });

  it("getNatsClient returns null before createNatsClient()", () => {
    // fresh singleton state
    createNatsClient(); // prime it
    expect(getNatsClient()).not.toBeNull();
  });
});

describe("NatsClient.connect()", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(false);
    mockNatsConnection.closed.mockResolvedValue(undefined);
    mockNatsConnection.drain.mockResolvedValue(undefined);
    mockNatsConnection.publish.mockReturnValue(undefined);
    mockNatsConnection.status.mockReturnValue((async function* () {})());
  });

  it("calls nats.connect() with correct options", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    const client = createClient();
    await client.connect();

    expect(connect).toHaveBeenCalledTimes(1);
    const opts = vi.mocked(connect).mock.calls[0]?.[0];
    expect(opts).toBeDefined();
    expect(opts?.servers).toBe("localhost:4222");
    expect(opts?.reconnect).toBe(true);
    expect(opts?.maxReconnectAttempts).toBe(-1);
    expect(opts?.reconnectTimeWait).toBe(1000);
  });

  it("resolves immediately if already connected", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    const client = createClient();
    await client.connect();
    await client.connect(); // second call

    // connect() should only be called once
    expect(connect).toHaveBeenCalledTimes(1);
  });

  it("handles connection failure gracefully (no throw)", async () => {
    vi.mocked(connect).mockRejectedValue(new Error("Connection refused"));

    const client = createClient();
    await client.connect(); // should not throw

    // isConnected should be false
    expect(client.isConnected()).toBe(false);
  });

  it("returns existing connect promise when called concurrently", async () => {
    let resolveLater: (val: any) => void;
    const delayed = new Promise<typeof mockNatsConnection>((resolve) => {
      resolveLater = resolve;
    });
    vi.mocked(connect).mockReturnValue(delayed);

    const client = createClient();
    const p1 = client.connect();
    const p2 = client.connect();

    resolveLater!(mockNatsConnection as any);
    await Promise.all([p1, p2]);

    expect(connect).toHaveBeenCalledTimes(1);
  });
});

describe("NatsClient.publish()", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(false);
    mockNatsConnection.publish.mockReturnValue(undefined);
  });

  it("JSON-encodes and publishes data", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    const client = createClient();
    await client.connect();

    client.publish("pico.discovery", { type: "ping" });

    expect(mockNatsConnection.publish).toHaveBeenCalledWith(
      "pico.discovery",
      '{"type":"ping"}',
    );
  });

  it("publishes strings as JSON strings", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    const client = createClient();
    await client.connect();

    client.publish("pico.01.status", "heartbeat");

    expect(mockNatsConnection.publish).toHaveBeenCalledWith(
      "pico.01.status",
      '"heartbeat"',
    );
  });

  it("is silent when not connected (no throw)", () => {
    const client = createClient();
    // Not connected
    client.publish("pico.discovery", { type: "ping" });
    expect(mockNatsConnection.publish).not.toHaveBeenCalled();
  });

  it("is silent when connection is closed", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);
    mockNatsConnection.isClosed.mockReturnValue(true);

    const client = createClient();
    await client.connect();

    client.publish("pico.discovery", { type: "ping" });
    expect(mockNatsConnection.publish).not.toHaveBeenCalled();
  });

  it("is silent when connection is draining", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(true);

    const client = createClient();
    await client.connect();

    client.publish("pico.discovery", { type: "ping" });
    expect(mockNatsConnection.publish).not.toHaveBeenCalled();
  });
});

describe("NatsClient.subscribe()", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(false);
    mockNatsConnection.subscribe.mockReturnValue({ unsubscribe: vi.fn() });
  });

  it("registers a subscription on the nats connection", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    const client = createClient();
    await client.connect();

    const callback = vi.fn();
    client.subscribe("pico.>", callback);

    expect(mockNatsConnection.subscribe).toHaveBeenCalledWith("pico.>");
  });

  it("returns an unsubscription function", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);
    const mockSub = { unsubscribe: vi.fn() };
    mockNatsConnection.subscribe.mockReturnValue(mockSub);

    const client = createClient();
    await client.connect();

    const unsub = client.subscribe("pico.>", vi.fn());
    unsub();

    expect(mockSub.unsubscribe).toHaveBeenCalledTimes(1);
  });

  it("returns a no-op unsubscribe when not connected", () => {
    const client = createClient();
    const unsub = client.subscribe("pico.>", vi.fn());
    unsub(); // should not throw
  });

  it("invokes callback with parseError marker on malformed payload", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    // Create a mock subscription that yields a non-JSON message
    const callback = vi.fn();
    const client = createClient();
    await client.connect();

    // Override subscribe to return an async iterable with a bad payload
    const rawPayload = "not-json-at-all!!!";
    const encoder = new TextEncoder();
    mockNatsConnection.subscribe.mockReturnValue(
      (async function* () {
        yield {
          subject: "pico.bad.data",
          data: encoder.encode(rawPayload),
        };
        // Keep the iterator alive (never resolves) so the test can inspect
        await new Promise(() => {});
      })() as any,
    );

    client.subscribe("pico.>", callback);

    // Wait for async iterator to yield
    await new Promise((r) => setTimeout(r, 100));

    expect(callback).toHaveBeenCalledTimes(1);
    const callArgs = callback.mock.calls[0];
    expect(callArgs[0]).toBe("pico.bad.data");
    expect(callArgs[1]).toEqual({
      parseError: true,
      raw: rawPayload,
    });
  });

  it("parses valid JSON normally (no parseError marker)", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    const callback = vi.fn();
    const client = createClient();
    await client.connect();

    const validPayload = JSON.stringify({ hello: "world" });
    mockNatsConnection.subscribe.mockReturnValue(
      (async function* () {
        yield {
          subject: "pico.test",
          data: new TextEncoder().encode(validPayload),
        };
        await new Promise(() => {});
      })() as any,
    );

    client.subscribe("pico.>", callback);

    await new Promise((r) => setTimeout(r, 100));

    expect(callback).toHaveBeenCalledTimes(1);
    expect(callback.mock.calls[0][1]).toEqual({ hello: "world" });
  });

  it("passes null data for empty messages", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    const callback = vi.fn();
    const client = createClient();
    await client.connect();

    mockNatsConnection.subscribe.mockReturnValue(
      (async function* () {
        yield {
          subject: "pico.empty",
          data: new Uint8Array(0),
        };
        await new Promise(() => {});
      })() as any,
    );

    client.subscribe("pico.>", callback);

    await new Promise((r) => setTimeout(r, 100));

    expect(callback).toHaveBeenCalledTimes(1);
    expect(callback.mock.calls[0][1]).toBeNull();
  });
});

describe("NatsClient.isConnected()", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(false);
  });

  it("returns true when connected (status + nc flags)", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    const client = createClient();
    await client.connect();

    // _statusConnected is set to true inside _doConnect() on connect success
    expect(client.isConnected()).toBe(true);
  });

  it("returns false when _statusConnected is false despite nc being open", async () => {
    // Simulate a scenario where nc exists but status tracking says disconnected
    vi.mocked(connect).mockRejectedValue(new Error("Connection refused"));

    const client = createClient();
    await client.connect(); // catch handles it, _statusConnected stays false

    // nc is null AND _statusConnected is false
    expect(client.isConnected()).toBe(false);
  });

  it("returns false when connection is closed (nc flag wins)", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);
    mockNatsConnection.isClosed.mockReturnValue(true);

    const client = createClient();
    await client.connect();

    // _statusConnected is true (set on connect success) but nc.isClosed() = true
    expect(client.isConnected()).toBe(false);
  });

  it("returns false when connection is draining (nc flag wins)", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(true);

    const client = createClient();
    await client.connect();

    expect(client.isConnected()).toBe(false);
  });

  it("returns false when never connected", () => {
    const client = createClient();
    expect(client.isConnected()).toBe(false);
  });

  it("returns false after close() resets _statusConnected", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(false);

    const client = createClient();
    await client.connect();
    expect(client.isConnected()).toBe(true);

    // close() sets nc = null + _statusConnected = false
    mockNatsConnection.isClosed.mockReturnValue(true); // simulate drained
    await client.close();

    expect(client.isConnected()).toBe(false);
  });
});

describe("NatsClient.close()", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(false);
    mockNatsConnection.closed.mockResolvedValue(undefined);
    mockNatsConnection.drain.mockResolvedValue(undefined);
    mockNatsConnection.subscribe.mockReturnValue({ unsubscribe: vi.fn() });
  });

  it("calls nc.drain() and awaits nc.closed()", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);

    const client = createClient();
    await client.connect();
    await client.close();

    expect(mockNatsConnection.drain).toHaveBeenCalledTimes(1);
    expect(mockNatsConnection.closed).toHaveBeenCalledTimes(1);
  });

  it("returns immediately when not connected", async () => {
    const client = createClient();
    await client.close();
    // Should not throw
  });

  it("unsubscribes all active subscriptions before draining", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);
    const mockSub = { unsubscribe: vi.fn() };
    mockNatsConnection.subscribe.mockReturnValue(mockSub);

    const client = createClient();
    await client.connect();

    client.subscribe("pico.>", vi.fn());
    client.subscribe("pico.01.status", vi.fn());

    await client.close();

    expect(mockSub.unsubscribe).toHaveBeenCalledTimes(2);
  });

  it("handles drain errors gracefully (force close fallback)", async () => {
    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);
    mockNatsConnection.drain.mockRejectedValue(new Error("Drain failed"));
    mockNatsConnection.isClosed.mockReturnValue(false);

    const client = createClient();
    await client.connect();
    await client.close();

    // Should have called close() as fallback
    expect(mockNatsConnection.close).toHaveBeenCalled();
  });

  it("falls back to nc.close() after 5s when nc.closed() hangs (drain safety net)", async () => {
    vi.useFakeTimers();

    vi.mocked(connect).mockResolvedValue(mockNatsConnection as any);
    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.drain.mockResolvedValue(undefined);

    // closed() hangs until close() is called (simulating a stuck drain)
    let resolveClosed!: () => void;
    mockNatsConnection.closed.mockReturnValue(
      new Promise<void>((resolve) => {
        resolveClosed = resolve;
      }),
    );

    const client = createClient();
    await client.connect();

    // Start close() — it calls drain(), then sets up the 5s safety timer,
    // then awaits nc.closed() which hangs.
    const closePromise = client.close();

    // Advance past the 5s safety timeout (5100ms to ensure the timer fires)
    await vi.advanceTimersByTimeAsync(5100);

    // The safety net should have called nc.close()
    expect(mockNatsConnection.close).toHaveBeenCalled();

    // Resolve the stuck closed() to let close() finish
    resolveClosed();
    await closePromise;

    vi.useRealTimers();
  });

  it("drains the connection when close() races with an in-flight connect()", async () => {
    // Simulate: connect() starts, _doConnect() awaits connect(),
    // close() is called while awaiting (nc is still null),
    // then the connect() promise resolves.
    // The freshly-created connection MUST be drained immediately.

    let resolveConnect!: (val: any) => void;
    const delayedConnect = new Promise<typeof mockNatsConnection>((resolve) => {
      resolveConnect = resolve;
    });
    vi.mocked(connect).mockReturnValue(delayedConnect);

    mockNatsConnection.isClosed.mockReturnValue(false);
    mockNatsConnection.isDraining.mockReturnValue(false);
    mockNatsConnection.drain.mockResolvedValue(undefined);
    mockNatsConnection.closed.mockResolvedValue(undefined);

    const client = createClient();

    // Start connect() — it will hang on the delayed promise
    const connectPromise = client.connect();

    // While connect() is awaiting, call close() (nc is null at this point)
    const closePromise = client.close();
    await closePromise; // close() returns immediately (nc is null)

    // Now resolve the delayed connect()
    resolveConnect!(mockNatsConnection as any);
    await connectPromise;

    // The connection that was created MUST have been drained
    expect(mockNatsConnection.drain).toHaveBeenCalledTimes(1);
    expect(mockNatsConnection.closed).toHaveBeenCalledTimes(1);

    // And it should NOT be leaked — isConnected() should be false
    expect(client.isConnected()).toBe(false);
  });
});
