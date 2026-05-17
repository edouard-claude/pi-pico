# pico-nats

**Pi-agent extension + TinyGo firmware** to control Waveshare Pico-OLED-1.3 displays via NATS, directly from your [Pi](https://github.com/earendil-works/pi-coding-agent) coding agent sessions.

```
┌───────────────┐         NATS (demo.nats.io)        ┌───────────────────┐
│  Pi Agent      │ ◄──────────────────────────────► │  Pico W RP2040    │
│  pico-nats ext │   publish / subscribe             │  OLED SH1107 128×64│
└───────┬───────┘                                    └───────────────────┘
        │                                                   │
   /pico 1 ──────────────────────────────────────►  pico-01.display
   /display Hello ───────────────────────────────►  show "Hello"
        │                                                   │
        │◄── pico.*.status (heartbeat 30s) ────────────────┘
```

## Features

- **Zero-config Pi commands** — `/pico 1`, `/display Hello`, `/pico-status`
- **Auto-display** — the Pico shows what Pi is doing in real-time (tool calls, turns)
- **Session-aware** — session name shown on the Pico status bar
- **Multi-Pico** — up to 4 Picos, each with its own identity and NATS subject
- **French accents** — custom OLED font with é, è, ê, ç, à, etc.
- **Graceful reconnection** — WiFi retry (5 attempts) + NATS infinite reconnect
- **Auto-scroll + buttons** — long messages scroll automatically, manual control with KEY0/KEY1

## Project structure

```
pico/
├── pico-nats/                  # Pi extension (TypeScript)
│   ├── index.ts                # Extension entry point + commands
│   ├── nats.ts                 # NATS client wrapper
│   └── package.json
│
├── pico-nats-firmware/         # Pico W firmware (TinyGo)
│   ├── main.go                 # WiFi, OLED driver, NATS client, display loop
│   ├── protocol.go             # NATS message format, status, discovery
│   ├── display_test.go         # OLED driver tests
│   ├── Makefile                # Build & flash for 4 Picos
│   ├── go.mod / go.sum
│   └── zdefault_config.go      # Default WiFi/NATS config
│
└── README.md
```

## Requirements

### Pi extension
- [Pi coding agent](https://github.com/earendil-works/pi-coding-agent) installed
- Node.js ≥ 20

### Pico firmware
- [TinyGo](https://tinygo.org/) ≥ 0.41
- Go ≥ 1.26
- Raspberry Pi Pico W + [Waveshare Pico-OLED-1.3](https://www.waveshare.com/pico-oled-1.3.htm)

## Quick start

### 1. Install the Pi extension

```bash
mkdir -p ~/.pi/agent/extensions/pico-nats
cp pico-nats/index.ts pico-nats/nats.ts ~/.pi/agent/extensions/pico-nats/
cd ~/.pi/agent/extensions/pico-nats
npm install
```

Then in Pi: `/reload`

### 2. Flash the Pico firmware

```bash
cd pico-nats-firmware

# Flash Pico #1 with your WiFi credentials
WIFI_SSID="MyWiFi" WIFI_PASS="MyPassword" make flash-pico01

# Flash Pico #2 (different identity)
WIFI_SSID="MyWiFi" WIFI_PASS="MyPassword" make flash-pico02
```

The Pico must be in bootloader mode (hold BOOTSEL while plugging in USB).

### 3. Use it

```
/pico 1              # Plug session into Pico #1
/display Hello World # Show message on the OLED
/pico-status         # Check all 4 Picos
/pico-off            # Unplug
```

## Pi commands

| Command | Description |
|---------|-------------|
| `/pico 1-4` | Plug this session into a Pico. Shows footer `NATS ✓ pico-01`. |
| `/pico-off` | Unplug. Hides the footer. |
| `/display <text>` | Send text to the plugged Pico OLED. |
| `/pico-status` | Widget with all 4 Picos' status (auto-clears after 10s). |
| `/pico-clear [id]` | Clear a Pico display (default: plugged one). |
| `/pico-sleep [id]` | Turn off OLED. |
| `/pico-wake [id]` | Turn on OLED. |

## Auto-display

When a session is plugged into a Pico, the display automatically follows Pi's activity:

| Pi event | Pico display |
|----------|-------------|
| Prompt starts | `🤖 Pi thinking…` |
| Tool called | `🔧 shell` / `🔧 read file` / `🔧 GitHub` … |
| Prompt done | `✓ Done` |

No need to type `/display` — it just works.

## NATS subjects

| Subject | Direction | Purpose |
|---------|-----------|---------|
| `pico.{id}.display` | Pi → Pico | Display commands (show, clear, sleep, wake) |
| `pico.{id}.status` | Pico → Pi | Heartbeat every 30s (state, uptime, WiFi RSSI) |
| `pico.discovery` | Pi → Pico | Ping → Pico responds with its status |

The default broker is `demo.nats.io:4222` (Synadia's public NATS server). For production, run your own `nats-server`.

## Display message format

```json
{
  "type": "display",
  "action": "show",
  "sessionId": "my-session",
  "text": "Hello from Pi!"
}
```

Actions: `show`, `clear`, `sleep`, `wake`

## Firmware configuration

Override at build time via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `WIFI_SSID` | `TamarunPublic` | WiFi network name |
| `WIFI_PASS` | (empty) | WiFi password |
| `NATS_HOST` | `demo.nats.io` | NATS broker hostname |

Example:

```bash
WIFI_SSID="Office" WIFI_PASS="s3cret" NATS_HOST="nats.mycorp.com" make flash-pico01
```

The Makefile validates inputs and generates a temporary Go config file at build time. No secrets are committed.

## Hardware

- **Display**: SH1107 128×64 monochrome OLED (SPI)
- **Font**: 5×7 bitmap with French accented characters
- **Pins**: DC=GP8, CS=GP9, RST=GP12, SCK=GP10, SDO=GP11, KEY0=GP15, KEY1=GP17
- **WiFi**: CYW43439 (Pico W built-in)

## License

MIT
