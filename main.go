package main

import (
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	bm "github.com/charmbracelet/wish/bubbletea"
	figure "github.com/common-nighthawk/go-figure"
	"github.com/muesli/termenv"
	"golang.org/x/image/draw"
)

// ─── STYLES ───────────────────────────────────────────────────────────────────

var (
	docStyle = lipgloss.NewStyle().Padding(1, 3)

	leftStyle = lipgloss.NewStyle().PaddingRight(4)

	nameStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF79C6"))

	taglineStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#BD93F9")).
			MarginBottom(1)

	bioStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#8BE9FD")).
			Width(48)

	dividerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#44475A"))

	activeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF79C6")).
			Bold(true)

	inactiveStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6272A4"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#44475A")).
			MarginTop(1)

	starStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFD700"))

	contentStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#BD93F9")).
			Padding(1, 2).
			Width(50).
			Foreground(lipgloss.Color("#F8F8F2"))
)

// ─── DATA — EDIT THESE! ───────────────────────────────────────────────────────

const (
	yourName    = "YASHA"
	yourTagline = "undergrad  ·  final year  ·  cool stuff "
	yourBio     = `Too many thoughts, not enough notebooks.
Learning, unlearning, and figuring it out
one day at a time — at the intersection of
technology and what it means to be human.`
)

var menuItems = []string{"Creations", "Reflections", "Contacts"}

const (
	asciiRamp     = " .'`^\\\",:;Il!i><~+_-?][}{1)(|\\/tfjrxnuvczXYUJCLQ0OZmwqpdbkhao*#MW&8%B@$"
	contrastBoost = 1.15
)

func renderSection(name string) string {
	pink := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF79C6"))
	purple := lipgloss.NewStyle().Foreground(lipgloss.Color("#BD93F9"))
	blue := lipgloss.NewStyle().Foreground(lipgloss.Color("#8BE9FD"))

	switch name {
	case "Creations":
		return lipgloss.JoinVertical(lipgloss.Left,
			pink.Render("Projects & Work"),
			pink.Render("──────────────────"),
			purple.Render("Billing Buddy"),
			blue.Render("  AI-powered self-billing cart"),
			"",
			purple.Render("RingGuard GNN"),
			blue.Render("  Multi-hop anti-money laundering"),
			blue.Render("  and fraud-ring detection"),
		)
	case "Reflections":
		return strings.Join([]string{
			pink.Render("Art & Inspiration"),
			pink.Render("─────────────────────"),
			blue.Render("I collect things that make me feel something."),
			"",
			purple.Render("Pinterest board") + blue.Render(" — a mood in my life:"),
			blue.Render("  pinterest.com/yashawini"),
			"",
			blue.Render("More thoughts brewing..."),
		}, "\n")
	case "Contacts":
		return strings.Join([]string{
			pink.Render("Get in Touch"),
			pink.Render("────────────────"),
			pink.Render("Email:") + blue.Render("    muraliyasha11@gmail.com"),
			pink.Render("GitHub:") + blue.Render("   github.com/yash-ing"),
		}, "\n")
	}
	return ""
}

// ─── MODEL ────────────────────────────────────────────────────────────────────

type model struct {
	cursor       int
	asciiArt     string
	activeView   string
	stars        [8]string
	tick         int
	bioLen       int
	sectionLines int
	starColorIdx int
	cursorFrames []string
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Millisecond*300, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// colorizeArt applies a purple/pink gradient to plain-text ASCII art
// so it's visually distinct instead of flat monochrome noise.
func colorizeArt(art string) string {
	art = strings.ReplaceAll(art, "\r\n", "\n")
	art = strings.ReplaceAll(art, "\r", "\n")
	art = strings.TrimRight(art, "\n")
	lines := strings.Split(art, "\n")
	gradient := []string{
		"#BD93F9", "#D6A6FF", "#E6B8FF",
		"#FF79C6", "#F5A6D8", "#FF79C6",
		"#E6B8FF", "#D6A6FF", "#BD93F9",
	}
	var colored []string
	for i, line := range lines {
		c := gradient[i%len(gradient)]
		styled := lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Render(line)
		colored = append(colored, styled)
	}
	return strings.Join(colored, "\n")
}

// imageToHalfBlocks renders a cropped portrait as grayscale ANSI ASCII.
func imageToHalfBlocks(path string, cols, rows int) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return "", err
	}
	bounds := src.Bounds()
	cropX := bounds.Dx() / 5
	cropY := bounds.Dy() * 33 / 100
	cropW := bounds.Dx() * 3 / 5
	cropH := bounds.Dy() * 59 / 100
	src = src.(interface {
		SubImage(r image.Rectangle) image.Image
	}).SubImage(image.Rect(cropX, cropY, cropX+cropW, cropY+cropH))

	srcBounds := src.Bounds()
	pixRows := rows * 2
	dst := image.NewRGBA(image.Rect(0, 0, cols, pixRows))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, srcBounds, draw.Over, nil)

	// Pre-compute all luminance values for contrast stretching
	lums := make([][]float64, pixRows)
	minL, maxL := 1.0, 0.0
	for y := 0; y < pixRows; y++ {
		lums[y] = make([]float64, cols)
		for x := 0; x < cols; x++ {
			r, g, b, _ := dst.At(x, y).RGBA()
			l := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 65535.0
			lums[y][x] = l
			if l < minL {
				minL = l
			}
			if l > maxL {
				maxL = l
			}
		}
	}
	// Contrast stretch
	span := maxL - minL
	if span < 0.01 {
		span = 1.0
	}

	// Normalize all luminances to 0..1 then boost contrast so mid-tones spread apart.
	for y := 0; y < pixRows; y++ {
		for x := 0; x < cols; x++ {
			v := (lums[y][x] - minL) / span
			v = (v-0.5)*contrastBoost + 0.5
			if v < 0 {
				v = 0
			}
			if v > 1 {
				v = 1
			}
			lums[y][x] = v
		}
	}

	contrast := 3.5
	sigmoid := func(v float64) float64 {
		return 1.0 / (1.0 + math.Exp(-contrast*(v-0.5)))
	}
	sLow := sigmoid(0)
	sHigh := sigmoid(1)

	var sb strings.Builder
	steps := float64(len(asciiRamp) - 1)
	for y := 0; y < pixRows; y += 2 {
		for x := 0; x < cols; x++ {
			topS := (sigmoid(lums[y][x]) - sLow) / (sHigh - sLow)
			botS := (sigmoid(lums[y+1][x]) - sLow) / (sHigh - sLow)
			avg := (topS + botS) * 0.5
			idx := int(math.Round(avg * steps))
			if idx < 0 {
				idx = 0
			}
			if idx >= len(asciiRamp) {
				idx = len(asciiRamp) - 1
			}
			gray := uint8(avg * 255)
			fmt.Fprintf(&sb, "\x1b[38;2;%[1]d;%[1]d;%[1]dm%c", gray, asciiRamp[idx])
		}
		sb.WriteString("\x1b[0m")
		if y+2 < pixRows {
			sb.WriteRune('\n')
		}
	}
	return sb.String(), nil
}

func assetPath(name string) string {
	executable, err := os.Executable()
	if err == nil {
		path := filepath.Join(filepath.Dir(executable), name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return name
}

func loadPhotoArt() (string, error) {
	return imageToHalfBlocks(assetPath("photo.jpg"), 42, 22)
}

func initialModel() model {
	asciiArt, imageErr := loadPhotoArt()
	if imageErr != nil || asciiArt == "" {
		art, artErr := os.ReadFile(assetPath("ascii-art.txt"))
		if artErr == nil && len(strings.TrimSpace(string(art))) > 0 {
			asciiArt = colorizeArt(string(art))
		} else {
			log.Printf("could not load photo portrait (%v) or ASCII art (%v)", imageErr, artErr)
		}
	}
	return model{
		cursor:       0,
		asciiArt:     asciiArt,
		cursorFrames: []string{"+", ">", "»", "›", ">"},
	}
}

func (m model) Init() tea.Cmd {
	return tickCmd()
}

// ─── UPDATE ───────────────────────────────────────────────────────────────────

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "up", "k", "left", "h":
			m.activeView = ""
			m.sectionLines = 0
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j", "right", "l":
			m.activeView = ""
			m.sectionLines = 0
			if m.cursor < len(menuItems)-1 {
				m.cursor++
			}
		case "enter", " ":
			selected := menuItems[m.cursor]
			if m.activeView == selected {
				m.activeView = ""
				m.sectionLines = 0
			} else {
				m.activeView = selected
				m.sectionLines = 0
			}
		case "esc", "b":
			m.activeView = ""
			m.sectionLines = 0
		}
	case tickMsg:
		pool := []string{"*", "+", ".", "~", "*", " ", " ", " ", " ", " ", " ", "~", "."}
		for i := range m.stars {
			m.stars[i] = pool[rand.Intn(len(pool))]
		}
		m.tick++
		m.starColorIdx++
		if m.bioLen < len(yourBio) {
			m.bioLen += 2
		}
		if m.activeView != "" {
			sectionContent := renderSection(m.activeView)
			totalLines := len(strings.Split(sectionContent, "\n"))
			if m.sectionLines < totalLines {
				m.sectionLines++
			}
		}
		return m, tickCmd()
	}
	return m, nil
}

// ─── VIEW ─────────────────────────────────────────────────────────────────────

func (m model) View() string {
	funnyLine := lipgloss.NewStyle().Foreground(lipgloss.Color("#8fc453")).Italic(true).Render("[ squint your eyes, it helps ]")
	left := leftStyle.PaddingTop(3).PaddingRight(4).Render(m.asciiArt + "\n\n" + funnyLine)

	figName := nameStyle.Render(figure.NewFigure(yourName, "slant", true).String())
	scanChars := []string{"▓", "░", "▓", "░", "▒", " ", "░", "▓", "░", "▓"}
	scanLine := ""
	for i := 0; i < 40; i++ {
		scanLine += scanChars[(i+m.tick)%len(scanChars)]
	}
	scanLineStyled := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#3d0a3d")).
		Render(scanLine)
	starsStr := fmt.Sprintf("%s %s %s  yash-ing  %s %s %s",
		m.stars[0], m.stars[1], m.stars[2],
		m.stars[3], m.stars[4], m.stars[5])
	starColors := []string{"#FF79C6", "#BD93F9", "#8BE9FD", "#FFD700", "#BD93F9"}
	currentStarColor := starColors[m.starColorIdx%len(starColors)]
	starLine := lipgloss.NewStyle().
		Foreground(lipgloss.Color(currentStarColor)).
		Width(45).
		Align(lipgloss.Center).
		Render(starsStr)
	name := lipgloss.JoinVertical(lipgloss.Left, figName, scanLineStyled, "", starLine)
	tagline := taglineStyle.Render(yourTagline)
	bio := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("#BD93F9")).
			Italic(true).
			Width(45).
			Render("Too many thoughts, not enough notebooks."),
		lipgloss.NewStyle().
			Foreground(lipgloss.Color("#33bcda")).
			Italic(true).
			Width(45).
			Render("Learning, unlearning, and figuring it out\none day at a time \u2014 at the intersection of\ntechnology and what it means to be human."),
	)
	divider := lipgloss.NewStyle().Foreground(lipgloss.Color("#FF79C6")).Render("────") +
		lipgloss.NewStyle().Foreground(lipgloss.Color("#2a73cb")).Render(" About ") +
		lipgloss.NewStyle().Foreground(lipgloss.Color("#FF79C6")).Render("──────────────────────")

	menu := ""
	for i, item := range menuItems {
		if i > 0 {
			menu += "   "
		}
		if m.cursor == i {
			cursor := m.cursorFrames[m.tick%len(m.cursorFrames)]
			menu += activeStyle.Render(cursor + " " + item)
		} else {
			menu += inactiveStyle.Render("  " + item)
		}
	}

	hour := time.Now().Hour()
	greeting := "good morning"
	if hour >= 12 && hour < 17 {
		greeting = "good afternoon"
	}
	if hour >= 17 && hour < 21 {
		greeting = "good evening"
	}
	if hour >= 21 || hour < 5 {
		greeting = "good night"
	}
	helpStr := greeting + ", stranger  \u00b7  arrows navigate  \u00b7  enter to open  \u00b7  q to quit"
	help := helpStyle.Render(helpStr)

	content := ""
	if m.activeView != "" {
		sectionFull := renderSection(m.activeView)
		lines := strings.Split(sectionFull, "\n")
		visibleLines := lines[:min(m.sectionLines, len(lines))]
		content = "\n" + contentStyle.Render(strings.Join(visibleLines, "\n"))
	}

	rightContent := lipgloss.JoinVertical(
		lipgloss.Left,
		name,
		"",
		tagline,
		"",
		bio,
		"",
		divider,
		"",
		menu,
		content,
		help,
	)
	right := lipgloss.NewStyle().PaddingTop(3).Render(rightContent)
	layout := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	return docStyle.Render(layout)
}

// ─── HELPERS ──────────────────────────────────────────────────────────────────

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

// ─── MAIN ─────────────────────────────────────────────────────────────────────

func main() {
	lipgloss.SetColorProfile(termenv.TrueColor)
	port := getEnv("PORT", "2222")

	s, err := wish.NewServer(
		wish.WithAddress("0.0.0.0:"+port),
		wish.WithHostKeyPath(getEnv("HOST_KEY_PATH", assetPath(filepath.Join(".ssh", "term_info_ed25519")))),
		wish.WithMiddleware(
			bm.Middleware(func(ssh.Session) (tea.Model, []tea.ProgramOption) {
				return initialModel(), []tea.ProgramOption{tea.WithAltScreen()}
			}),
		),
	)
	if err != nil {
		log.Fatalln("Could not create SSH server:", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("✅ SSH server starting on port %s", port)
	log.Printf("   Connect with: ssh localhost -p %s", port)

	go func() {
		if err = s.ListenAndServe(); err != nil {
			log.Fatalln("Server error:", err)
		}
	}()

	<-done
	log.Println("Shutting down SSH server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	s.Shutdown(ctx)
}
