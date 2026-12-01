package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestInitialModelUsesPhotoArt(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)

	m := initialModel()
	if !strings.Contains(m.asciiArt, "\x1b[38;2;") {
		t.Fatal("expected photo art to include truecolor styling")
	}
	if strings.Contains(m.asciiArt, "\r") {
		t.Fatal("expected photo art to contain no carriage returns")
	}
	if got := strings.Count(m.asciiArt, "\n") + 1; got != 22 {
		t.Fatalf("expected all 22 photo art rows, got %d", got)
	}
	if lipgloss.Width(m.asciiArt) == 0 {
		t.Fatal("expected the photo art to have a visible terminal width")
	}
}

func TestCreationsListsBothProjects(t *testing.T) {
	section := renderSection("Creations")
	for _, text := range []string{
		"Billing Buddy",
		"AI-powered self-billing cart",
		"RingGuard GNN",
		"Multi-hop anti-money laundering",
		"and fraud-ring detection",
	} {
		if !strings.Contains(section, text) {
			t.Errorf("Creations section is missing %q", text)
		}
	}
}

func TestColorizeArtNormalizesWindowsLineEndings(t *testing.T) {
	colored := colorizeArt("AA\r\nBB\r\n")
	if strings.Contains(colored, "\r") {
		t.Fatal("expected carriage returns to be removed")
	}
	if strings.Count(colored, "\n") != 1 {
		t.Fatalf("expected two rendered lines, got %d", strings.Count(colored, "\n")+1)
	}
}
