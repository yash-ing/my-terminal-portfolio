# terminal-website — Build Log & Deployment Guide

A fully interactive personal website that runs over SSH, built in Go using Bubbletea, Lipgloss, and Wish.  
Connect to it with a single command: `ssh yourserver.com -p 2222`

---

## What This Is

Instead of a normal web page, this is a **terminal UI served over SSH**. Anyone who SSHs into your server on port 2222 gets a live, interactive personal page — with animations, a menu, sections, and ASCII art — all rendered in their terminal.

No browser. No HTML. Pure terminal.

---

## Project Structure

```
my-terminal-website/
├── main.go               ← entire app logic (server + UI)
├── photo.jpg             ← source image for the generated portrait
├── ascii-art.txt          ← fallback portrait if photo processing fails
├── ascii-art-blocks.txt   ← retained alternate artwork (not selected by the app)
├── go.mod / go.sum       ← Go module dependencies
├── Dockerfile            ← for containerized deployment
└── .ssh/
    └── term_info_ed25519 ← auto-generated SSH host key (do not delete)
```

---

## Tech Stack

| Library                      | Purpose                                                 |
| ---------------------------- | ------------------------------------------------------- |
| `charmbracelet/wish`         | SSH server — accepts connections, handles keys          |
| `charmbracelet/bubbletea`    | Elm-architecture UI framework for the terminal          |
| `charmbracelet/lipgloss`     | Terminal styling — colors, borders, padding, alignment  |
| `common-nighthawk/go-figure` | Renders the large YASHA figlet banner                   |
| `golang.org/x/image/draw`    | Resizes the source photo for terminal portrait rendering |

---

## Features Built Today

### 1. Core SSH Terminal Website

- Wish SSH server on port `2222` (configurable via `PORT` env var)
- Bubbletea TUI served over SSH with full alt-screen mode
- Host key auto-generated at `.ssh/term_info_ed25519`
- Graceful shutdown on `SIGINT`/`SIGTERM` with 30s timeout

### 2. Two-Panel Layout

- **Left panel** — ASCII art portrait, padded to align vertically with right panel
- **Right panel** — Name banner, stars line, tagline, bio, divider, menu, section content, help bar

### 3. Twinkling Star Animation (`tickMsg` every 300ms)

- Stars pool: `* + . ~ ` (ASCII-safe, Windows CMD compatible)
- Pool heavily weighted toward spaces → only 1–2 stars visible at a time → natural sparse twinkle
- Displayed as: `* .  yash-ing  ~ *` centered below the YASHA banner
- Star color cycles through pink → purple → blue → gold every tick via `starColorIdx`

### 4. YASHA Figlet Banner

- Large slant-font figlet rendered in bold pink (`#FF79C6`)
- Followed by a scrolling **scanline effect** (40 chars of `▓░▒` shifting left each tick) in dark purple `#3d0a3d` — subtle CRT glow

### 5. Bio Typing Animation

- `bioLen` field starts at 0, increments by 2 each tick
- Bio text is revealed character by character on load
- Stops incrementing once fully revealed

### 6. Animated Menu Cursor

- Active item cursor cycles through `+ > » › >` each tick
- Reuses the existing `tick` counter — no extra state

### 7. Section Reveal Animation

- `sectionLines` counter starts at 0 when a section opens
- Each tick, one more line of section content becomes visible
- Resets to 0 whenever section changes or closes

### 8. Styled Divider with Label

```
────  about  ──────────────────────
```

Pink bars + blue label using separate lipgloss renders joined inline.

### 9. Time-Based Greeting in Help Bar

Dynamically says:

- `good morning, stranger` (5am–noon)
- `good afternoon, stranger` (noon–5pm)
- `good evening, stranger` (5pm–9pm)
- `good night, stranger` (9pm–5am)

### 10. Colored Section Content

Each section uses a 3-color scheme:

- **Pink** `#FF79C6` — headings, labels
- **Purple** `#BD93F9` — item names
- **Blue** `#8BE9FD` — descriptions, links, values

The Creations section lists Billing Buddy, an AI-powered self-billing cart, and RingGuard GNN, a multi-hop anti-money-laundering and fraud-ring detection project.

### 11. Photo-Based Portrait

The app crops `photo.jpg` to the centered, lower portrait area and converts it to a 42-column, 22-row grayscale ANSI image. `ascii-art.txt` is used as a fallback if photo loading or conversion fails. The renderer uses ASCII characters for compatibility with Windows Command Prompt.

### 12. Vertical Alignment

- Right panel has `PaddingTop(3)` so YASHA banner starts lower, aligned with ASCII art
- Left panel has `PaddingTop(3)` + `PaddingRight(4)` for spacing

---

## How to Run Locally

### Prerequisites

- Go 1.21+ installed
- Windows Terminal or any `xterm-256color` terminal recommended

### Build & Run

```powershell
cd my-terminal-website
go build -o terminal-website.exe .
.\terminal-website.exe
```

### Connect (from another terminal)

```powershell
ssh localhost -p 2222
```

### Environment Variables

| Variable        | Default                  | Description          |
| --------------- | ------------------------ | -------------------- |
| `PORT`          | `2222`                   | SSH server port      |
| `HOST_KEY_PATH` | `.ssh/term_info_ed25519` | Path to SSH host key |

---

## Editing Your Content

Everything personal is at the top of `main.go` under `DATA — EDIT THESE!`:

```go
const (
    yourName    = "YASHA"
    yourTagline = "undergrad  ·  pre-final year  ·  cool stuff"
    yourBio     = `Too many thoughts...`
)
```

Section content is in the `renderSection()` function. Edit the strings there.

The portrait is generated from `photo.jpg` on each SSH connection. If photo loading fails, the app uses `ascii-art.txt`. Changes to either asset are picked up by the next SSH connection without rebuilding.

---

## Keyboard Controls (for visitors)

| Key                          | Action               |
| ---------------------------- | -------------------- |
| `↑` / `↓` or `h`/`j`/`k`/`l` | Navigate menu        |
| `Enter` or `Space`           | Open / close section |
| `Esc` or `b`                 | Close section        |
| `q` or `Ctrl+C`              | Quit                 |

---

## Deployment

> **TODO — fill this in before deploying**

### Option A — Direct on a Linux VPS (recommended)

1. Build for Linux on your Windows machine:

   ```powershell
   $env:GOOS="linux"; $env:GOARCH="amd64"
   go build -o terminal-website .
   ```

2. Upload to your server:

   ```bash
   scp terminal-website user@yourserver.com:/opt/terminal-website/
   scp ascii-art.txt user@yourserver.com:/opt/terminal-website/
   scp ascii-art-blocks.txt user@yourserver.com:/opt/terminal-website/
   ```

3. Create a systemd service at `/etc/systemd/system/terminal-website.service`:

   ```ini
   [Unit]
   Description=SSH Terminal Website
   After=network.target

   [Service]
   WorkingDirectory=/opt/terminal-website
   ExecStart=/opt/terminal-website/terminal-website
   Restart=always
   Environment=PORT=2222

   [Install]
   WantedBy=multi-user.target
   ```

4. Enable and start:

   ```bash
   sudo systemctl daemon-reload
   sudo systemctl enable terminal-website
   sudo systemctl start terminal-website
   ```

5. Open the firewall:

   ```bash
   sudo ufw allow 2222/tcp
   ```

6. Test:
   ```bash
   ssh yourserver.com -p 2222
   ```

---

### Option B — Docker

A `Dockerfile` is already in the project. Build and run:

```bash
docker build -t terminal-website .
docker run -d -p 2222:2222 --name terminal-website terminal-website
```

Or with Docker Compose:

```yaml
version: "3"
services:
  terminal-website:
    build: .
    ports:
      - "2222:2222"
    restart: always
```

---

### Notes for Production

- The SSH host key at `.ssh/term_info_ed25519` must persist across restarts — if it changes, returning visitors will get a host key mismatch warning. Mount it as a volume in Docker or keep it on the server.
- Port `2222` needs to be open in your cloud provider's firewall/security group rules in addition to `ufw`.
- If port 2222 is blocked, you can change `PORT` to `22` if your server's regular SSH is on a different port, or use `443` for clients behind strict firewalls.


### 2. On-the-Fly Photo Portrait

The app processes `photo.jpg` for each new SSH connection:
- **Portrait crop**: Uses the centered lower portion of the image to focus on the face.
- **Terminal-aware sizing**: Resamples directly to 42 columns by 44 luminance samples, displayed as 22 character rows.
- **Moderate contrast**: Applies a restrained contrast curve without sharpening the photo's fine pattern noise.
- **Grayscale ANSI**: Maps luminance to a 69-character density ramp and 24-bit grayscale foreground colors.
- **Fallback**: Uses `ascii-art.txt` if the photo is missing or cannot be decoded.

### 3. Deployment Updates

- **Docker**: Switched to golang:1.25-alpine to match local go.mod requirements.
- **Fly.io**: Configured for port 22 (public) mapping to 2222 (internal). Added billing verification step prerequisite.

### 4. UI Polish

- Added unnyLine caption: [ squint your eyes, it helps ]
- Increased vertical spacing between portrait and caption.
- Uses the photo-based portrait first, with `ascii-art.txt` retained as a fallback.