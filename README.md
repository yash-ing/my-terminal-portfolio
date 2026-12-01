<div align="center">

# `YASHA // TUI`

### A personal portfolio that lives in your terminal.

**SSH in. Explore around. No browser tab required.**

`Go` · `Bubble Tea` · `Lip Gloss` · `Wish`

</div>

---

This is not a regular website pretending to be a terminal. It is an interactive **terminal user interface (TUI)** served over SSH: a little portrait, a little motion, and a few things I have been building and thinking about.

```text
┌───────────────────────────────────────────────┐
│  YASHA                         ✦  ✧  yash-ing │
│                                               │
│  [ portrait ]       Creations                 │
│                     Reflections               │
│                     Contacts                  │
└───────────────────────────────────────────────┘
```

## ✨ Inside the terminal

- **A portrait made for text mode** — `photo.jpg` is rendered as terminal art, with `ascii-art.txt` as a fallback.
- **A little motion** — a blinking-style banner, drifting scanline, and twinkling stars.
- **A keyboard-first menu** — explore Creations, Reflections, and Contacts without leaving the terminal.
- **Terminal-friendly color** — a pink, purple, and cyan palette.

### Featured creations

| Project | What it is |
|---|---|
| **Billing Buddy** | An AI-powered self-billing cart |
| **RingGuard GNN** | Multi-hop anti-money-laundering and fraud-ring detection |

## ⌨️ Controls

| Keys | Action |
|---|---|
| `↑` / `↓`, `j` / `k` | Move through the menu |
| `Enter` / `Space` | Open or close a section |
| `Esc` / `b` | Return to the menu |
| `q` / `Ctrl+C` | Quit |

## 🚀 Run it locally

### Requirements

- Go **1.25 or newer**
- An SSH client (built in on current Windows, macOS, and most Linux systems)

In PowerShell, from the project directory:

```powershell
cd E:\ssh_perweb\my-terminal-website
go test ./...
go run .
```

Keep that server window open. In a second terminal, connect:

```powershell
ssh localhost -p 2222
```

If port `2222` is already in use, start the app on another port:

```powershell
$env:PORT = "2223"
go run .
```

Then connect with `ssh localhost -p 2223`.

## 🐳 Run with Docker

Docker Desktop must be running. Build the image from the project directory:

```powershell
docker build -t my-terminal-website:local .
```

Run it on host port `2223` (the container listens on `2222`):

```powershell
docker run --rm --name terminal-website-local -p 2223:2222 my-terminal-website:local
```

In another terminal:

```powershell
ssh localhost -p 2223
```

Stop the container with `Ctrl+C` in the window where it is running.

## ⚙️ Configuration

| Variable | Default | Purpose |
|---|---:|---|
| `PORT` | `2222` | Port the SSH server listens on |
| `HOST_KEY_PATH` | `.ssh/term_info_ed25519` | Location of the SSH server's host key |

For deployments, keep the host key on persistent storage so its identity remains stable across restarts. The project excludes `.ssh/` from Git and the Docker build context; **never commit or bake a private host key into the image**.

> This is a public-facing terminal experience, not a private shell. Avoid putting secrets or sensitive information in its content.

## 🧰 Built with

- [Go](https://go.dev/) — server and application
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — interactive TUI
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — terminal styling and layout
- [Wish](https://github.com/charmbracelet/wish) — SSH server for terminal applications
- [go-figure](https://github.com/common-nighthawk/go-figure) — the name banner

## 📁 Project files

```text
.
├── main.go             # SSH server and TUI
├── main_test.go        # UI and portrait tests
├── photo.jpg           # Source for the terminal portrait
├── ascii-art.txt       # Portrait fallback
├── Dockerfile          # Multi-stage container build
└── go.mod / go.sum     # Go dependencies
```

## 🌐 Deploy

For the complete Docker-to-Fly.io and custom-domain walkthrough, see the [deployment guide](../ssh_terminal_website_guide.md).

