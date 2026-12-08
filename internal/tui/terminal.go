package tui

import (
	"io"
	"strings"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Detect capabilities on the same output used by Bubble Tea, including
// terminfo and environment hints. Unknown terminal names retain basic ANSI
// colors rather than being treated as monochrome merely for being unknown.
func newTerminalRenderer(w io.Writer, env []string) *lipgloss.Renderer {
	r := lipgloss.NewRenderer(w)
	// NO_COLOR uses any nonempty value, not just a boolean value.
	for _, entry := range env {
		if value, ok := strings.CutPrefix(entry, "NO_COLOR="); ok && value != "" {
			r.SetColorProfile(termenv.Ascii)
			return r
		}
	}
	switch colorprofile.Detect(w, env) {
	case colorprofile.TrueColor:
		r.SetColorProfile(termenv.TrueColor)
	case colorprofile.ANSI256:
		r.SetColorProfile(termenv.ANSI256)
	case colorprofile.ANSI:
		r.SetColorProfile(termenv.ANSI)
	default:
		r.SetColorProfile(termenv.Ascii)
	}
	return r
}
