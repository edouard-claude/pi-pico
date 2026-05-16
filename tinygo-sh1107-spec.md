# TinyGo SH1107 Driver — Spécification Technique

**Version:** 1.0
**Date:** 2026-04-22
**Hardware:** Waveshare Pico-OLED-1.3 (SKU 19376)
**MCU:** Raspberry Pi Pico (RP2040)
**Langage:** Go (TinyGo 0.40.1+, Go 1.25)

---

## 1. Hardware

### 1.1 Contrôleur d'affichage

Le SH1107 (Sino Wealth) est un contrôleur OLED monochrome avec les caractéristiques suivantes :

- SRAM interne : 128 × 128 bits (16 384 pixels)
- Résolution effective de l'écran : 64 × 128 pixels (moitié de la SRAM utilisée)
- 256 niveaux de contraste
- Interfaces supportées : SPI 4 fils, I2C, 6800, 8080
- Pompe de charge DC-DC intégrée (pas d'alimentation externe nécessaire)
- Tension : 3,3V

### 1.2 Module Waveshare Pico-OLED-1.3

- Interface par défaut : **SPI** (I2C nécessite une modification hardware des résistances au dos du PCB)
- HAT direct : se branche sur les headers du Pico sans câblage
- 2 boutons utilisateur (KEY0, KEY1)
- Dimensions : 52 × 25 mm, poids : 11g

### 1.3 Pinout

| Fonction    | GPIO   | Rôle                          |
|-------------|--------|-------------------------------|
| DC          | GP8    | Data/Command select           |
| CS          | GP9    | Chip Select (actif LOW)       |
| CLK (SCK)   | GP10   | SPI Clock                     |
| DIN (MOSI)  | GP11   | SPI Data In (Master→Slave)    |
| RST         | GP12   | Reset (actif LOW)             |
| KEY0        | GP15   | Bouton 0 (pull-up, actif LOW) |
| KEY1        | GP17   | Bouton 1 (pull-up, actif LOW) |

### 1.4 Conflit GP12 RST / SPI1 SDI

TinyGo assigne GP12 comme SDI (MISO) par défaut pour SPI1. Le module Waveshare utilise GP12 comme ligne RST du display. Quand SPI1 se configure, il prend le contrôle de GP12 et casse la ligne RST.

**Solution validée :**

1. Effectuer le reset hardware AVANT la configuration SPI
2. Rediriger SDI vers un pin inutilisé (GP28)
3. Reconfigurer GP12 comme sortie GPIO après le SPI.Configure

```
Séquence obligatoire :
  GP12 → Output → RST pulse (HIGH → LOW → HIGH)
  SPI1.Configure(SDI=GP28)
  GP12 → Output → HIGH (reclaim)
```

---

## 2. Communication SPI

### 2.1 Protocole

Le SH1107 utilise un SPI unidirectionnel (write-only). Le pin MISO est physiquement absent du module.

- **Mode SPI :** CPOL=0, CPHA=0 (Mode 0)
- **Fréquence :** 4 MHz (validé ; max théorique ~10 MHz)
- **Bit order :** MSB first

### 2.2 Distinction Commande / Donnée

Le pin DC (Data/Command) détermine le type de transfert :

| DC  | Type     | Usage                        |
|-----|----------|------------------------------|
| LOW | Commande | Registres de configuration   |
| HIGH| Donnée   | Pixels du framebuffer        |

### 2.3 Primitives SPI

```go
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
```

Note : utiliser `machine.SPI1.Tx(tx, nil)` et non `spi.Transfer(b)` ; cette dernière est moins fiable sur certaines versions de TinyGo.

---

## 3. Jeu d'instructions SH1107

### 3.1 Contrôle de l'affichage

| Commande     | Octets | Description                              |
|--------------|--------|------------------------------------------|
| `0xAE`       | 1      | Display OFF (sleep)                      |
| `0xAF`       | 1      | Display ON                               |
| `0xA4`       | 1      | Mode normal (affichage suit la RAM)      |
| `0xA5`       | 1      | Tous les pixels ON (test hardware)       |
| `0xA6`       | 1      | Normal : pixel=1 → allumé               |
| `0xA7`       | 1      | Inversé : pixel=0 → allumé              |
| `0x81, val`  | 2      | Contraste (0x00 min → 0xFF max)          |

### 3.2 Adressage mémoire

| Commande       | Octets | Description                            |
|----------------|--------|----------------------------------------|
| `0xB0`–`0xBF`  | 1      | Sélection de page (0–15)              |
| `0x00`–`0x0F`  | 1      | Adresse colonne basse (bits 3:0)      |
| `0x10`–`0x1F`  | 1      | Adresse colonne haute (bits 7:4)      |
| `0xDC, val`    | 2      | Display start line (0x00–0x7F)        |
| `0xD3, val`    | 2      | Display offset (0x00–0x7F)            |

### 3.3 Orientation

| Commande | Octets | Description                                       |
|----------|--------|---------------------------------------------------|
| `0xA0`   | 1      | Segment re-map normal (col 0 → SEG0)             |
| `0xA1`   | 1      | Segment re-map miroir (col 127 → SEG0) **← validé** |
| `0xC0`   | 1      | COM scan normal (COM0 → COM63) **← validé**      |
| `0xC8`   | 1      | COM scan inversé (COM63 → COM0)                   |

Combinaison validée pour texte lisible avec USB à gauche : **`0xA1, 0xC0`**

### 3.4 Configuration hardware

| Commande       | Octets | Description                           |
|----------------|--------|---------------------------------------|
| `0xA8, val`    | 2      | MUX ratio (0x00–0x7F)               |
| `0xDA, val`    | 2      | Configuration pins COM                |
| `0xD5, val`    | 2      | Clock divider + oscillator freq      |
| `0xD9, val`    | 2      | Période de pré-charge                |
| `0xDB, val`    | 2      | Niveau VCOMH deselect                |
| `0xAD, val`    | 2      | Mode DC-DC (0x8A=ON, 0x8B=OFF)      |

---

## 4. Séquence d'initialisation

Séquence validée sur hardware Waveshare Pico-OLED-1.3 :

```
0xAE            Display OFF
0xD5, 0x51      Clock divide ratio
0xA8, 0x3F      MUX ratio = 64 (lignes actives)
0xD3, 0x60      Display offset = 96 (128 - 64 + 32 padding)
0xDC, 0x00      Start line = 0
0xAD, 0x8A      DC-DC ON (pompe de charge interne)
0xA1            Segment re-map miroir
0xC0            COM scan normal
0xDA, 0x12      COM pins config
0x81, 0xDF      Contraste = 223/255
0xD9, 0x22      Pre-charge period
0xDB, 0x35      VCOMH deselect = 0.77 × Vcc
0xA4            Follow RAM content
0xA6            Normal display
0xAF            Display ON
```

Délai recommandé : 2ms entre chaque commande, 200ms après Display ON.

---

## 5. Organisation de la mémoire

### 5.1 Layout SRAM

Le SH1107 a 128 × 128 bits de SRAM organisés en 16 pages de 128 colonnes.
L'écran 64 × 128 n'utilise que 64 colonnes (colonnes 0–63).

```
SRAM (128 × 128):
┌─────────────────────────────────┐
│ Page 0  : 128 colonnes × 8 bits│  ← lignes 0–7
│ Page 1  : 128 colonnes × 8 bits│  ← lignes 8–15
│ ...                             │
│ Page 15 : 128 colonnes × 8 bits│  ← lignes 120–127
└─────────────────────────────────┘

Écran physique (64 × 128):
  Seules les colonnes 0–63 sont visibles.
  Les 16 pages couvrent les 128 lignes.
```

### 5.2 Framebuffer Go

```go
const (
    W     = 64   // largeur écran
    H     = 128  // hauteur écran
    pages = 16   // H / 8
)

var buf [pages * W]byte  // 1024 octets
```

### 5.3 Correspondance pixel → buffer

Un pixel à la position (x, y) avec x ∈ [0, 63] et y ∈ [0, 127] :

```
page  = y / 8
bit   = y % 8
index = page × W + x
```

Pour allumer :  `buf[index] |= 1 << bit`
Pour éteindre : `buf[index] &^= 1 << bit`

```go
func setPixel(x, y int) {
    if x < 0 || x >= W || y < 0 || y >= H {
        return
    }
    buf[(y/8)*W+x] |= 1 << uint(y%8)
}

func clearPixel(x, y int) {
    if x < 0 || x >= W || y < 0 || y >= H {
        return
    }
    buf[(y/8)*W+x] &^= 1 << uint(y%8)
}
```

### 5.4 Envoi du framebuffer (flush)

Chaque page est envoyée séquentiellement : sélection de page, positionnement colonne 0, puis 64 octets de données.

```go
func flush() {
    for p := 0; p < pages; p++ {
        writeCmd(0xB0 | byte(p))  // page
        writeCmd(0x00)             // colonne basse = 0
        writeCmd(0x10)             // colonne haute = 0
        writeData(buf[p*W : (p+1)*W])
    }
}
```

Temps de transfert estimé à 4 MHz : ~2ms pour 1024 octets + overhead commandes ≈ 3ms par frame.

---

## 6. Fonctions runtime

### 6.1 Contraste dynamique

```go
func setContrast(val byte) {
    writeCmd(0x81)
    writeCmd(val)
}
```

### 6.2 Inversion d'affichage

```go
func setInverted(inv bool) {
    if inv {
        writeCmd(0xA7) // inversé
    } else {
        writeCmd(0xA6) // normal
    }
}
```

### 6.3 Display ON/OFF

Éteint l'affichage sans effacer la RAM. Utile pour économiser l'énergie.

```go
func setDisplayOn(on bool) {
    if on {
        writeCmd(0xAF)
    } else {
        writeCmd(0xAE)
    }
}
```

### 6.4 Scroll vertical

Le registre start line décale virtuellement l'affichage sans modifier la RAM.

```go
func scrollTo(line byte) {
    writeCmd(0xDC)
    writeCmd(line & 0x7F)
}
```

---

## 7. Boutons

Les deux boutons sont câblés en pull-up interne. L'état appuyé correspond à LOW.

```go
key0 := machine.GP15
key1 := machine.GP17
key0.Configure(machine.PinConfig{Mode: machine.PinInputPullup})
key1.Configure(machine.PinConfig{Mode: machine.PinInputPullup})

// Lecture
if !key0.Get() {
    // KEY0 appuyé
}
```

Debounce recommandé : 200–300ms `time.Sleep` après détection.

---

## 8. Contraintes TinyGo

| Contrainte                          | Impact                                      |
|-------------------------------------|----------------------------------------------|
| Go 1.26 non supporté (TinyGo 0.40) | Utiliser Go 1.25 en parallèle              |
| Pas de driver SH1107 (drivers v0.34)| Driver raw SPI obligatoire                  |
| GP12 = SPI1 SDI par défaut          | Rediriger SDI vers GP28                     |
| `spi.Transfer` peu fiable           | Utiliser `machine.SPI1.Tx(tx, nil)`         |
| Mémoire limitée (264KB SRAM Pico)   | Framebuffer = 1KB ; reste libre pour la logique |

---

## 9. Séquence de boot complète

```
1. time.Sleep(2s)              — attente connexion série USB
2. GP12 → Output               — configurer RST
3. RST pulse (H→L→H, 100ms)   — reset hardware display
4. SPI1.Configure(SDI=GP28)    — init SPI sans conflit GP12
5. GP12 → Output, HIGH         — reclaim RST
6. DC, CS → Output, CS HIGH    — préparer lignes de contrôle
7. Séquence init SH1107        — 24 commandes (§4)
8. Clear framebuffer            — buf = [0x00...]
9. Dessiner                     — setPixel, drawText, etc.
10. flush()                     — envoyer à l'écran
11. Boucle principale           — polling boutons, mise à jour
```

---

## 10. API publique proposée

```go
// Initialisation
func Init()                          // boot complet (§9)

// Framebuffer
func Clear()                         // efface le buffer
func Fill()                          // remplit le buffer
func SetPixel(x, y int)             // allume un pixel
func ClearPixel(x, y int)           // éteint un pixel
func Flush()                         // envoie le buffer à l'écran

// Texte (police 5×7 intégrée)
func DrawText(x, y int, s string)   // affiche une chaîne

// Contrôle display
func SetContrast(val byte)          // 0x00–0xFF
func SetInverted(inv bool)          // noir ↔ blanc
func SetDisplayOn(on bool)          // veille / réveil
func ScrollTo(line byte)            // scroll vertical

// Boutons
func Key0Pressed() bool             // KEY0 (GP15)
func Key1Pressed() bool             // KEY1 (GP17)
```

---

## 11. Limitations connues

- Monochrome uniquement (1 bit par pixel, pas de niveaux de gris)
- Pas de scroll horizontal hardware (seulement vertical via start line)
- Pas de DMA SPI dans TinyGo (transfert bloquant)
- Refresh rate limité par SPI à 4 MHz : ~330 FPS théorique, ~60 FPS pratique avec logique Go
- La police 5×7 intégrée ne supporte que ASCII 32–127
- L'écran a une durée de vie OLED limitée (~30 000 heures) ; éviter l'affichage statique prolongé (burn-in)
