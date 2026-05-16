//go:build tinygo

package main

import (
	"errors"
	"io"
	"log/slog"
	"machine"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/soypat/cyw43439"
	"github.com/soypat/cyw43439/examples/cywnet"
	"github.com/soypat/lneto/tcp"
)

// WiFi + NATS configuration.
// Values may be overridden at build time via a generated zgen_pico_config.go
// file that sets these vars in an init() function.
var (
	wifiSSID     = "TamarunPublic"
	wifiPassword = ""
	natsHost     = "demo.nats.io"
)
const natsPort = 4222

// NATS subject names.
const natsDiscoverySubject = "pico.discovery"

// OLED pins
var (
	dc   = machine.GP8
	cs   = machine.GP9
	rst  = machine.GP12
	key0 = machine.GP15
	key1 = machine.GP17
)

// Screen dimensions and layout
const (
	W            = 64
	H            = 128
	spiPages     = 16
	charsPerLine = 21 // H / 6
	msgLines     = 5  // lines 1-5 for message content
	lineHeight   = 9  // 7px char + 2px gap
)

var buf [spiPages * W]byte

// Global state
var (
	cystack  *cywnet.Stack
	logger   *slog.Logger
	natsConn *tcp.Conn // current NATS connection, for ACK publishing
)

// Display state (only accessed from main goroutine)
var (
	statusText       = "Starting..."
	currentLines     []string
	currentSessionID string
	scrollOffset     int
	displayState     = "starting"
	lastDisplayTime  time.Time
)

var msgChan = make(chan displayMsg, 1)
var statusChan = make(chan string, 4)

// Firmware uptime tracking
var startTime = time.Now()

func uptime() float64 {
	return time.Since(startTime).Seconds()
}

// wifiRssi returns the WiFi RSSI in dBm.
// Currently returns 0 — the cyw43439 driver does not yet expose RSSI
// (tracked in epic-001-02 technical notes).
func wifiRssi() int {
	return 0
}

// ====== OLED Driver ======

func writeCmd(cmd byte) {
	dc.Low()
	cs.Low()
	machine.SPI1.Tx([]byte{cmd}, nil)
	cs.High()
}

func writeData(data []byte) {
	dc.High()
	cs.Low()
	machine.SPI1.Tx(data, nil)
	cs.High()
}

func cmdDisplayOn(on bool) {
	if on {
		writeCmd(0xAF)
	} else {
		writeCmd(0xAE)
	}
}

func setPixel(x, y int) {
	if x < 0 || x >= W || y < 0 || y >= H {
		return
	}
	buf[(y/8)*W+x] |= 1 << uint(y%8)
}

func clear() {
	for i := range buf {
		buf[i] = 0
	}
}

func flush() {
	for p := 0; p < spiPages; p++ {
		writeCmd(0xB0 | byte(p))
		writeCmd(0x00)
		writeCmd(0x10)
		writeData(buf[p*W : (p+1)*W])
	}
}

var font5x7 = [96][5]byte{
	{0x00, 0x00, 0x00, 0x00, 0x00}, {0x00, 0x00, 0x5F, 0x00, 0x00},
	{0x00, 0x07, 0x00, 0x07, 0x00}, {0x14, 0x7F, 0x14, 0x7F, 0x14},
	{0x24, 0x2A, 0x7F, 0x2A, 0x12}, {0x23, 0x13, 0x08, 0x64, 0x62},
	{0x36, 0x49, 0x55, 0x22, 0x50}, {0x00, 0x05, 0x03, 0x00, 0x00},
	{0x00, 0x1C, 0x22, 0x41, 0x00}, {0x00, 0x41, 0x22, 0x1C, 0x00},
	{0x08, 0x2A, 0x1C, 0x2A, 0x08}, {0x08, 0x08, 0x3E, 0x08, 0x08},
	{0x00, 0x50, 0x30, 0x00, 0x00}, {0x08, 0x08, 0x08, 0x08, 0x08},
	{0x00, 0x60, 0x60, 0x00, 0x00}, {0x20, 0x10, 0x08, 0x04, 0x02},
	{0x3E, 0x51, 0x49, 0x45, 0x3E}, {0x00, 0x42, 0x7F, 0x40, 0x00},
	{0x42, 0x61, 0x51, 0x49, 0x46}, {0x21, 0x41, 0x45, 0x4B, 0x31},
	{0x18, 0x14, 0x12, 0x7F, 0x10}, {0x27, 0x45, 0x45, 0x45, 0x39},
	{0x3C, 0x4A, 0x49, 0x49, 0x30}, {0x01, 0x71, 0x09, 0x05, 0x03},
	{0x36, 0x49, 0x49, 0x49, 0x36}, {0x06, 0x49, 0x49, 0x29, 0x1E},
	{0x00, 0x36, 0x36, 0x00, 0x00}, {0x00, 0x56, 0x36, 0x00, 0x00},
	{0x00, 0x08, 0x14, 0x22, 0x41}, {0x14, 0x14, 0x14, 0x14, 0x14},
	{0x41, 0x22, 0x14, 0x08, 0x00}, {0x02, 0x01, 0x51, 0x09, 0x06},
	{0x32, 0x49, 0x79, 0x41, 0x3E}, {0x7E, 0x11, 0x11, 0x11, 0x7E},
	{0x7F, 0x49, 0x49, 0x49, 0x36}, {0x3E, 0x41, 0x41, 0x41, 0x22},
	{0x7F, 0x41, 0x41, 0x22, 0x1C}, {0x7F, 0x49, 0x49, 0x49, 0x41},
	{0x7F, 0x09, 0x09, 0x01, 0x01}, {0x3E, 0x41, 0x41, 0x51, 0x32},
	{0x7F, 0x08, 0x08, 0x08, 0x7F}, {0x00, 0x41, 0x7F, 0x41, 0x00},
	{0x20, 0x40, 0x41, 0x3F, 0x01}, {0x7F, 0x08, 0x14, 0x22, 0x41},
	{0x7F, 0x40, 0x40, 0x40, 0x40}, {0x7F, 0x02, 0x04, 0x02, 0x7F},
	{0x7F, 0x04, 0x08, 0x10, 0x7F}, {0x3E, 0x41, 0x41, 0x41, 0x3E},
	{0x7F, 0x09, 0x09, 0x09, 0x06}, {0x3E, 0x41, 0x51, 0x21, 0x5E},
	{0x7F, 0x09, 0x19, 0x29, 0x46}, {0x46, 0x49, 0x49, 0x49, 0x31},
	{0x01, 0x01, 0x7F, 0x01, 0x01}, {0x3F, 0x40, 0x40, 0x40, 0x3F},
	{0x1F, 0x20, 0x40, 0x20, 0x1F}, {0x7F, 0x20, 0x18, 0x20, 0x7F},
	{0x63, 0x14, 0x08, 0x14, 0x63}, {0x03, 0x04, 0x78, 0x04, 0x03},
	{0x61, 0x51, 0x49, 0x45, 0x43}, {0x00, 0x00, 0x7F, 0x41, 0x41},
	{0x02, 0x04, 0x08, 0x10, 0x20}, {0x41, 0x41, 0x7F, 0x00, 0x00},
	{0x04, 0x02, 0x01, 0x02, 0x04}, {0x40, 0x40, 0x40, 0x40, 0x40},
	{0x00, 0x01, 0x02, 0x04, 0x00}, {0x20, 0x54, 0x54, 0x54, 0x78},
	{0x7F, 0x48, 0x44, 0x44, 0x38}, {0x38, 0x44, 0x44, 0x44, 0x20},
	{0x38, 0x44, 0x44, 0x48, 0x7F}, {0x38, 0x54, 0x54, 0x54, 0x18},
	{0x08, 0x7E, 0x09, 0x01, 0x02}, {0x08, 0x14, 0x54, 0x54, 0x3C},
	{0x7F, 0x08, 0x04, 0x04, 0x78}, {0x00, 0x44, 0x7D, 0x40, 0x00},
	{0x20, 0x40, 0x44, 0x3D, 0x00}, {0x00, 0x7F, 0x10, 0x28, 0x44},
	{0x00, 0x41, 0x7F, 0x40, 0x00}, {0x7C, 0x04, 0x18, 0x04, 0x78},
	{0x7C, 0x08, 0x04, 0x04, 0x78}, {0x38, 0x44, 0x44, 0x44, 0x38},
	{0x7C, 0x14, 0x14, 0x14, 0x08}, {0x08, 0x14, 0x14, 0x18, 0x7C},
	{0x7C, 0x08, 0x04, 0x04, 0x08}, {0x48, 0x54, 0x54, 0x54, 0x20},
	{0x04, 0x3F, 0x44, 0x40, 0x20}, {0x3C, 0x40, 0x40, 0x20, 0x7C},
	{0x1C, 0x20, 0x40, 0x20, 0x1C}, {0x3C, 0x40, 0x30, 0x40, 0x3C},
	{0x44, 0x28, 0x10, 0x28, 0x44}, {0x0C, 0x50, 0x50, 0x50, 0x3C},
	{0x44, 0x64, 0x54, 0x4C, 0x44}, {0x00, 0x08, 0x36, 0x41, 0x00},
	{0x00, 0x00, 0x7F, 0x00, 0x00}, {0x00, 0x41, 0x36, 0x08, 0x00},
	{0x08, 0x08, 0x2A, 0x1C, 0x08}, {0x00, 0x00, 0x00, 0x00, 0x00},
}

// Extended glyphs for French accented characters.
// Accents use rows 0-1 which are free above lowercase letters.
// ç is shifted up 1 row to make room for the cedilla at row 6.
var extFont = map[rune][5]byte{
	// Acute (´): pixels at (r0,c3) and (r1,c2)
	'é': {0x38, 0x54, 0x56, 0x55, 0x18},
	// Grave (`): pixels at (r0,c1) and (r1,c2)
	'è': {0x38, 0x55, 0x56, 0x54, 0x18},
	// Circumflex (^): pixel at (r0,c2), (r1,c1), (r1,c3)
	'ê': {0x38, 0x56, 0x55, 0x56, 0x18},
	// Diaeresis (¨): pixels at (r0,c1) and (r0,c3)
	'ë': {0x38, 0x55, 0x54, 0x55, 0x18},

	'à': {0x20, 0x55, 0x56, 0x54, 0x78},
	'â': {0x20, 0x56, 0x55, 0x56, 0x78},

	'ù': {0x3C, 0x41, 0x42, 0x20, 0x7C},
	'û': {0x3C, 0x42, 0x41, 0x22, 0x7C},
	'ü': {0x3C, 0x41, 0x40, 0x21, 0x7C},

	'ô': {0x38, 0x46, 0x45, 0x46, 0x38},
	'ö': {0x38, 0x45, 0x44, 0x45, 0x38},

	// î: replace i-dot with circumflex
	'î': {0x00, 0x46, 0x7D, 0x42, 0x00},
	// ï: replace i-dot with two dots
	'ï': {0x00, 0x45, 0x7C, 0x41, 0x00},

	// ç: 'c' shifted up 1 row + cedilla hook at (r6,c2)(r6,c3)
	'ç': {0x1C, 0x22, 0x62, 0x62, 0x10},
}

// Uppercase accented → base uppercase (no room for accents in 7px tall uppercase)
var accentFallback = map[rune]rune{
	'É': 'E', 'È': 'E', 'Ê': 'E', 'Ë': 'E',
	'À': 'A', 'Â': 'A',
	'Ù': 'U', 'Û': 'U', 'Ü': 'U',
	'Ô': 'O', 'Ö': 'O',
	'Î': 'I', 'Ï': 'I',
	'Ç': 'C',
}

func getGlyph(r rune) [5]byte {
	if r >= 32 && r <= 127 {
		return font5x7[r-32]
	}
	if g, ok := extFont[r]; ok {
		return g
	}
	if base, ok := accentFallback[r]; ok {
		return font5x7[base-32]
	}
	return font5x7[0] // space
}

func drawText(x, y int, s string) {
	for _, r := range s {
		glyph := getGlyph(r)
		for col := 0; col < 5; col++ {
			bits := glyph[col]
			for row := 0; row < 7; row++ {
				if bits&(1<<uint(row)) != 0 {
					setPixel(x+row, y+col)
				}
			}
		}
		y += 6
	}
}

func initOLED() {
	rst.Configure(machine.PinConfig{Mode: machine.PinOutput})
	rst.High()
	time.Sleep(100 * time.Millisecond)
	rst.Low()
	time.Sleep(100 * time.Millisecond)
	rst.High()
	time.Sleep(200 * time.Millisecond)

	machine.SPI1.Configure(machine.SPIConfig{
		Frequency: 4_000_000,
		SCK:       machine.GP10,
		SDO:       machine.GP11,
		SDI:       machine.GP28,
	})
	rst.Configure(machine.PinConfig{Mode: machine.PinOutput})
	rst.High()
	dc.Configure(machine.PinConfig{Mode: machine.PinOutput})
	cs.Configure(machine.PinConfig{Mode: machine.PinOutput})
	cs.High()

	key0.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
	key1.Configure(machine.PinConfig{Mode: machine.PinInputPullup})

	for _, c := range []byte{
		0xAE, 0xD5, 0x51, 0xA8, 0x3F,
		0xD3, 0x60, 0xDC, 0x00,
		0xAD, 0x8A, 0xA1, 0xC0,
		0xDA, 0x12, 0x81, 0xDF,
		0xD9, 0x22, 0xDB, 0x35,
		0xA4, 0xA6, 0xAF,
	} {
		writeCmd(c)
		time.Sleep(2 * time.Millisecond)
	}
}

// ====== Word Wrap (rune-aware) ======

func wordWrap(text string, maxWidth int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return []string{""}
	}

	var lines []string
	line := ""
	for _, word := range words {
		for runeLen(word) > maxWidth {
			if line != "" {
				lines = append(lines, line)
				line = ""
			}
			head, tail := splitAtRune(word, maxWidth)
			lines = append(lines, head)
			word = tail
		}
		if word == "" {
			continue
		}
		if line == "" {
			line = word
		} else if runeLen(line)+1+runeLen(word) <= maxWidth {
			line += " " + word
		} else {
			lines = append(lines, line)
			line = word
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

// ====== Display ======

func drawHLine(x int) {
	for y := 0; y < H; y++ {
		setPixel(x, y)
	}
}

func refreshDisplay() {
	clear()

	// Status bar (x=0)
	drawText(0, 0, statusText)
	drawHLine(8)

	// Message content (x=10..46, 5 lines)
	if len(currentLines) > 0 {
		for i := 0; i < msgLines; i++ {
			idx := scrollOffset + i
			if idx >= len(currentLines) {
				break
			}
			drawText(10+i*lineHeight, 0, currentLines[idx])
		}
	}

	flush()
}

// ====== WiFi + NATS ======

func loopForeverStack() {
	for {
		send, recv, _ := cystack.RecvAndSend()
		if send == 0 && recv == 0 {
			time.Sleep(5 * time.Millisecond)
		}
	}
}

func runNATS() {
	lstack := cystack.LnetoStack()
	const pollTime = 5 * time.Millisecond
	rstack := lstack.StackRetrying(pollTime)

	statusChan <- "DNS..."
	logger.Info("resolving nats host", "host", natsHost)
	addrs, err := rstack.DoLookupIP(natsHost, 3*time.Second, 3)
	if err != nil || len(addrs) == 0 {
		logger.Error("dns resolve failed", "error", err)
		statusChan <- "DNS fail"
		return
	}
	natsAddr := netip.AddrPortFrom(addrs[0], natsPort)
	logger.Info("nats resolved", "addr", natsAddr.String())

	for {
		var conn tcp.Conn
		err = conn.Configure(tcp.ConnConfig{
			RxBuf:             make([]byte, 512),
			TxBuf:             make([]byte, 512),
			TxPacketQueueSize: 3,
		})
		if err != nil {
			logger.Error("tcp configure failed", "error", err)
			time.Sleep(5 * time.Second)
			continue
		}

		statusChan <- "NATS..."
		logger.Info("connecting to nats", "addr", natsAddr.String())

		lport := uint16(lstack.Prand32()>>17) + 1
		err = rstack.DoDialTCP(&conn, lport, natsAddr, 6*time.Second, 2)
		if err != nil {
			logger.Error("nats dial failed", "error", err)
			conn.Close()
			conn.Abort()
			time.Sleep(5 * time.Second)
			continue
		}

		logger.Info("nats connected")

		_, err = conn.Write([]byte("CONNECT {\"verbose\":false,\"pedantic\":false,\"name\":\"pico-oled\"}\r\n"))
		if err != nil {
			conn.Close()
			conn.Abort()
			continue
		}

		displaySubj := natsDisplaySubject()
		_, err = conn.Write([]byte("SUB " + displaySubj + " 1\r\n"))
		if err != nil {
			conn.Close()
			conn.Abort()
			continue
		}
		_, err = conn.Write([]byte("SUB " + natsDiscoverySubject + " 2\r\n"))
		if err != nil {
			conn.Close()
			conn.Abort()
			continue
		}

		logger.Info("subscribed", "display", displaySubj, "discovery", natsDiscoverySubject)
		statusChan <- "NATS OK"
		natsConn = &conn

		heartbeatDone := make(chan struct{})
		go heartbeatLoop(&conn, heartbeatDone)
		handleNATS(&conn)
		close(heartbeatDone) // signal heartbeat to stop before closing connection

		natsConn = nil
		conn.Close()
		conn.Abort()
		statusChan <- "Reconnecting"
		logger.Info("nats disconnected, reconnecting...")
		time.Sleep(5 * time.Second)
	}
}

func handleNATS(conn *tcp.Conn) {
	readBuf := make([]byte, 512)

	for {
		conn.SetReadDeadline(time.Now().Add(30 * time.Second))

		n, err := conn.Read(readBuf)
		if err != nil {
			if errors.Is(err, io.EOF) {
				logger.Info("nats connection closed")
			} else {
				logger.Error("nats read error", "error", err)
			}
			return
		}
		if n == 0 {
			time.Sleep(5 * time.Millisecond)
			continue
		}

		data := string(readBuf[:n])
		lines := strings.Split(data, "\r\n")

		for i, line := range lines {
			if line == "PING" {
				conn.Write([]byte("PONG\r\n"))
				continue
			}
			if line == "+OK" || line == "" {
				continue
			}

			if strings.HasPrefix(line, "MSG ") {
				ml := parseMSGLine(line)
				if i+1 >= len(lines) || (ml.length > 0 && len(lines[i+1]) < ml.length) {
					logger.Warn("msg payload truncated or missing", "sid", ml.sid, "expected", ml.length)
					continue
				}
				switch ml.sid {
				case "1": // display
					payload := lines[i+1]
					dm, err := parseDisplayJSON(payload)
					if err != nil {
						logger.Info("json parse error", "payload", payload, "error", err)
						continue
					}
					dm, ok := displayMsgFiltered(dm)
					if !ok {
						continue
					}
					logger.Info("display msg received", "action", dm.Action, "text", dm.Text, "sessionId", dm.SessionID)
					select {
					case msgChan <- dm:
					default:
						// Drain old, send new
						select {
						case <-msgChan:
						default:
						}
						msgChan <- dm
					}
				case "2": // discovery
					payload := lines[i+1]
					dm, err := parseDiscoveryJSON(payload)
					if err != nil {
						logger.Info("discovery parse error", "error", err)
						continue
					}
					if dm.Type == "discovery" && dm.Action == "ping" {
						publishStatus(conn)
						logger.Info("discovery ping responded")
					}
				default:
					// Unknown SID — silently skip
					logger.Info("msg on unknown sid", "sid", ml.sid, "subject", ml.subject)
				}
				continue
			}

			// Unrecognized protocol line (e.g. -ERR, INFO re-sent)
			logger.Warn("unrecognized nats line", "line", line)
		}
	}
}

// ====== Status Publishing & Heartbeat ======

// publishStatus sends the current Pico state on pico.{id}.status via the given NATS connection.
// It reads displayState, currentSessionID, and uptime/wifiRssi from package-level state.
func publishStatus(conn *tcp.Conn) {
	connPtr := conn
	if connPtr == nil {
		return
	}
	payload, err := buildStatusPayload(displayState, currentSessionID, uptime(), wifiRssi())
	if err != nil {
		logger.Error("status marshal failed", "error", err)
		return
	}
	pubLine := "PUB " + natsStatusSubject() + " " + strconv.Itoa(len(payload)) + "\r\n"
	if _, err := connPtr.Write([]byte(pubLine)); err != nil {
		logger.Error("status publish failed", "error", err)
		return
	}
	if _, err := connPtr.Write(payload); err != nil {
		logger.Error("status payload write failed", "error", err)
		return
	}
	if _, err := connPtr.Write([]byte("\r\n")); err != nil {
		logger.Error("status crlf write failed", "error", err)
		return
	}
	logger.Info("status published", "state", displayState, "sessionId", currentSessionID)
}

// heartbeatLoop publishes the status every 30s until the done channel is closed.
func heartbeatLoop(conn *tcp.Conn, done <-chan struct{}) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			publishStatus(conn)
		}
	}
}

// ====== Main ======

func main() {
	time.Sleep(2 * time.Second)
	logger = slog.New(slog.NewTextHandler(machine.Serial, &slog.HandlerOptions{Level: slog.LevelInfo}))
	logger.Info("starting pico-oled-nats")

	initOLED()
	statusText = "WiFi..."
	refreshDisplay()

	// WiFi connect with retries
	devcfg := cyw43439.DefaultWifiConfig()
	devcfg.Logger = logger
	var err error
	for attempt := 1; attempt <= 5; attempt++ {
		logger.Info("wifi attempt", "n", attempt)
		statusText = "WiFi " + strconv.Itoa(attempt) + "/5"
		refreshDisplay()
		cystack, err = cywnet.NewConfiguredPicoWithStack(wifiSSID, wifiPassword, devcfg, cywnet.StackConfig{
			Hostname:              "pico-oled",
			MaxTCPPorts:           1,
			EnableRxPacketCapture: true,
			EnableTxPacketCapture: true,
		})
		if err == nil {
			break
		}
		logger.Error("wifi failed", "error", err, "attempt", attempt)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		logger.Error("wifi failed after all attempts")
		statusText = "WiFi FAIL"
		refreshDisplay()
		for {
			time.Sleep(time.Second)
		}
	}

	go loopForeverStack()
	time.Sleep(100 * time.Millisecond) // yield pour laisser la goroutine reseau demarrer

	statusText = "DHCP..."
	refreshDisplay()
	logger.Info("requesting DHCP")
	dhcpResults, err := cystack.SetupWithDHCP(cywnet.DHCPConfig{
		RequestedAddr: netip.AddrFrom4([4]byte{192, 168, 1, 99}),
	})
	if err != nil {
		logger.Error("dhcp failed", "error", err)
		statusText = "DHCP FAIL"
		refreshDisplay()
		for {
			time.Sleep(time.Second)
		}
	}
	logger.Info("connected", "ip", dhcpResults.AssignedAddr.String())
	statusText = "IP OK"
	refreshDisplay()

	go runNATS()

	displayLoop()
}

func displayLoop() {
	scrollTick := time.Now()
	needRefresh := false

	for {
		// Drain status channel
		select {
		case s := <-statusChan:
			statusText = s
			needRefresh = true
		default:
		}

		// Check for new NATS messages
		select {
		case dm := <-msgChan:
			lastDisplayTime = time.Now()
			// Action dispatch — mirrors resolveAction() in protocol.go.
			// Keep logic synchronized between these two sites.
			switch dm.Action {
			case "show":
				currentLines = wordWrap(dm.Text, charsPerLine)
				currentSessionID = dm.SessionID
				displayState = "assigned"
				scrollOffset = 0
			case "clear":
				clear()
				currentLines = nil
				// displayState stays unchanged
			case "sleep":
				cmdDisplayOn(false)
				displayState = "idle"
			case "wake":
				cmdDisplayOn(true)
				if dm.SessionID != "" {
					currentSessionID = dm.SessionID
				}
				displayState = "assigned"
			}
			// Update status bar with state + session ID (truncated to 8 chars)
			statusText = formatStatusBar(displayState, currentSessionID)
			scrollTick = time.Now()
			needRefresh = true
		default:
		}

		// Auto-scroll every 2s if message needs scrolling
		if len(currentLines) > msgLines && time.Since(scrollTick) >= 2*time.Second {
			scrollOffset++
			if scrollOffset > len(currentLines)-msgLines {
				scrollOffset = 0
			}
			scrollTick = time.Now()
			needRefresh = true
		}

		// KEY0: manual scroll page up
		if !key0.Get() {
			if len(currentLines) > msgLines && scrollOffset > 0 {
				scrollOffset--
				scrollTick = time.Now()
				needRefresh = true
			}
			time.Sleep(300 * time.Millisecond) // debounce
		}

		// KEY1: manual scroll page down
		if !key1.Get() {
			if len(currentLines) > msgLines {
				scrollOffset++
				if scrollOffset > len(currentLines)-msgLines {
					scrollOffset = 0
				}
				scrollTick = time.Now()
				needRefresh = true
			}
			time.Sleep(300 * time.Millisecond) // debounce
		}

		// 60s inactivity fallback: show "En attente…" if no display message received
		if shouldShowFallback(displayState, time.Since(lastDisplayTime)) &&
			!(len(currentLines) == 1 && currentLines[0] == "En attente…") {
			currentLines = []string{"En attente…"}
			scrollOffset = 0
			needRefresh = true
		}

		// Maintain dynamic status bar when past connection phase
		if displayState != "starting" && len(statusChan) == 0 {
			expectedText := formatStatusBar(displayState, currentSessionID)
			if statusText != expectedText {
				statusText = expectedText
				needRefresh = true
			}
		}

		if needRefresh {
			refreshDisplay()
			needRefresh = false
		}

		time.Sleep(50 * time.Millisecond)
	}
}
