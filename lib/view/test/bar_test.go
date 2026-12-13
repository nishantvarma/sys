package view

import (
	"slices"
	"strings"
	"testing"

	"sys/lib/palette"
)

// TestBar: the bar names each tab in a chip from its left, the one shown
// bold, and says where each chip stands; a chip that does not fit is left
// off.
func TestBar(t *testing.T) {
	names := []string{"source", "render", "diff"}
	for _, c := range []struct {
		w     int
		text  string
		chips []Chip
	}{
		{40, "  source    render    diff  " + strings.Repeat(" ", 12),
			[]Chip{{0, 10, "source"}, {10, 20, "render"},
				{20, 28, "diff"}}},
		{24, "  source    render      ",
			[]Chip{{0, 10, "source"}, {10, 20, "render"}}},
	} {
		runs, at := Bar(names, 0, c.w)
		text := ""
		for _, r := range runs {
			text += r.Text
		}
		lit := Run{Text: "  source  ", Color: palette.Fore, Bold: true}
		if text != c.text || !slices.Equal(at, c.chips) ||
			!slices.Contains(runs, lit) {
			t.Errorf("%d wide: %q %v, the tab shown %+v; want %q"+
				" %v", c.w, text, at, runs, c.text, c.chips)
		}
	}
}
