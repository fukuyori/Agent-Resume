package tui

import (
	"io"
	"os"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/muesli/termenv"
)

func TestTerminalRendererColorSettings(t *testing.T) {
	for _, tt := range []struct {
		name string
		env  []string
		want termenv.Profile
	}{
		{"redirected", []string{"TERM=xterm-256color"}, termenv.Ascii},
		{"forced unknown terminal", []string{"TERM=agres-test-unknown", "CLICOLOR_FORCE=1"}, termenv.ANSI},
		{"forced truecolor", []string{"TERM=agres-test-unknown", "COLORTERM=truecolor", "CLICOLOR_FORCE=1"}, termenv.TrueColor},
		{"forced 256 colors", []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1"}, termenv.ANSI256},
		{"no color overrides force", []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1", "NO_COLOR=1"}, termenv.Ascii},
		{"no color nonboolean", []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1", "NO_COLOR=disabled"}, termenv.Ascii},
		{"empty no color", []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1", "NO_COLOR="}, termenv.ANSI256},
		{"dumb", []string{"TERM=dumb"}, termenv.Ascii},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := newTerminalRenderer(io.Discard, tt.env)
			if got := r.ColorProfile(); got != tt.want {
				t.Fatalf("profile = %s; want %s", got.Name(), tt.want.Name())
			}
			if r.Output().Writer() != io.Discard {
				t.Fatal("renderer is not using the supplied output")
			}
		})
	}
}

func TestUnknownTerminalOnTTY(t *testing.T) {
	if colorprofile.Detect(os.Stderr, []string{"TERM=xterm-256color"}) == colorprofile.NoTTY {
		t.Skip("requires a terminal on stderr")
	}
	for _, terminal := range []string{"xterm-gooztty", "agres-test-unknown"} {
		t.Run(terminal, func(t *testing.T) {
			r := newTerminalRenderer(os.Stderr, []string{"TERM=" + terminal})
			if r.ColorProfile() == termenv.Ascii {
				t.Fatal("unknown terminal was treated as monochrome")
			}
		})
	}
	r := newTerminalRenderer(os.Stderr, []string{"TERM=dumb"})
	if r.ColorProfile() != termenv.Ascii {
		t.Fatal("dumb terminal should remain monochrome")
	}
}
