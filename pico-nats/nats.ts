/**
 * NATS client module for the pico-nats Pi extension.
 *
 * Wraps the `nats` npm client with typed helpers for
 * connect, publish, subscribe, health status, and clean shutdown.
 *
 * Design decisions:
 * - Singleton factory `createNatsClient()` allows test injection of custom options.
 * - `getNatsClient()` returns the singleton for use by downstream code.
 * - All errors are handled silently — the client degrades gracefully.
 * - JSON encoding/decoding is explicit for error safety.
 */

import { connect, ConnectionOptions, NatsConnection, Subscription } from "nats";

// ---------------------------------------------------------------------------
// Public interface
// ---------------------------------------------------------------------------

export interface NatsClient {
  connect(): Promise<void>;
  publish(subject: string, data: unknown): void;
  subscribe(subject: string, callback: (subject: string, data: unknown) => void): () => void;
  isConnected(): boolean;
  close(): Promise<void>;
}

// ---------------------------------------------------------------------------
// Implementation
// ---------------------------------------------------------------------------

class NatsClientImpl implements NatsClient {
  private nc: NatsConnection | null = null;
  private connectPromise: Promise<void> | null = null;
  private subscriptions: Set<Subscription> = new Set();
  private unsubscribeCallbacks: Set<() => void> = new Set();
  private options: Partial<ConnectionOptions>;
  private _statusConnected = false;
  private _closing = false;

  constructor(options: Partial<ConnectionOptions> = {}) {
    this.options = {
      servers: "localhost:4222",
      reconnect: true,
      maxReconnectAttempts: -1,
      reconnectTimeWait: 1000,
      waitOnFirstConnect: false,
      timeout: 5000,
      ...options,
    };
  }

  async connect(): Promise<void> {
    if (this.nc && !this.nc.isClosed()) return;
    if (this.connectPromise) return this.connectPromise;

    this.connectPromise = this._doConnect();
    try {
      await this.connectPromise;
    } finally {
      this.connectPromise = null;
    }
  }

  private async _doConnect(): Promise<void> {
    try {
      const nc = await connect(this.options as ConnectionOptions);

      if (this._closing) {
        this._closing = false;
        try { await nc.drain(); await nc.closed(); } catch { nc.close(); }
        return;
      }

      this.nc = nc;
      this._statusConnected = true;

      // Track connection health via status events
      (async () => {
        try {
          for await (const s of nc.status()) {
            switch (s.type) {
              case "connect":
              case "reconnect":
                this._statusConnected = true;
                break;
              case "disconnect":
              case "reconnecting":
              case "error":
                this._statusConnected = false;
                break;
            }
          }
        } catch {
          this._statusConnected = false;
        }
      })();
    } catch {
      this._statusConnected = false;
    }
  }

  publish(subject: string, data: unknown): void {
    if (!this.nc || this.nc.isClosed() || this.nc.isDraining()) return;
    try {
      this.nc.publish(subject, JSON.stringify(data));
    } catch {
      // best-effort publish
    }
  }

  subscribe(
    subject: string,
    callback: (subject: string, data: unknown) => void,
  ): () => void {
    if (!this.nc || this.nc.isClosed()) return () => {};

    const sub = this.nc.subscribe(subject);
    this.subscriptions.add(sub);
    let cancelled = false;

    (async () => {
      try {
        for await (const m of sub) {
          if (cancelled) break;
          try {
            const data = m.data.length > 0
              ? JSON.parse(new TextDecoder().decode(m.data))
              : null;
            callback(m.subject, data);
          } catch {
            callback(m.subject, {
              parseError: true,
              raw: m.data.length > 0 ? new TextDecoder().decode(m.data) : null,
            });
          }
        }
      } catch {
        // subscription ended
      }
    })();

    const unsub = () => {
      cancelled = true;
      sub.unsubscribe();
      this.subscriptions.delete(sub);
      this.unsubscribeCallbacks.delete(unsub);
    };

    this.unsubscribeCallbacks.add(unsub);
    return unsub;
  }

  isConnected(): boolean {
    return this._statusConnected && this.nc !== null
      && !this.nc.isClosed() && !this.nc.isDraining();
  }

  async close(): Promise<void> {
    if (!this.nc) {
      this._closing = true;
      this.connectPromise = null;
      return;
    }

    for (const unsub of this.unsubscribeCallbacks) {
      try { unsub(); } catch { /* best-effort */ }
    }
    this.unsubscribeCallbacks.clear();
    this.subscriptions.clear();

    if (!this.nc.isClosed()) {
      try {
        await this.nc.drain();
        const safeTimeout = setTimeout(() => {
          if (this.nc && !this.nc.isClosed()) this.nc.close();
        }, 5000);
        try { await this.nc.closed(); } finally { clearTimeout(safeTimeout); }
      } catch {
        if (this.nc && !this.nc.isClosed()) this.nc.close();
      }
    }

    this.nc = null;
    this.connectPromise = null;
    this._statusConnected = false;
    this._closing = false;
  }
}

// ---------------------------------------------------------------------------
// Factory + singleton
// ---------------------------------------------------------------------------

let _instance: NatsClient | null = null;

export function createNatsClient(options?: Partial<ConnectionOptions>): NatsClient {
  _instance = new NatsClientImpl(options);
  return _instance;
}

export function getNatsClient(): NatsClient | null {
  return _instance;
}
