package main

import (
	"slices"
	"testing"

	"sys/lib/outline"
	"sys/lib/palette"
)

// The cursor on the w of work is a block, or in insert a beam at the left
// of the run the w starts. Its line looks like the rest: after a blank
// gutter, on the pane's ground.
func TestCursor(t *testing.T) {
	work := &outline.Node{Text: "work", Runs: []*outline.Node{
		{Text: "w", Cur: true}, {Text: "ork"},
	}}
	for _, c := range []struct {
		mode string
		want []run
	}{
		{"normal", []run{
			{text: " ", fg: palette.Fore},
			{text: "w", fg: palette.Back, bg: palette.Fore},
			{text: "ork", fg: palette.Fore},
		}},
		{"insert", []run{
			{text: " ", fg: palette.Fore},
			{text: "work", fg: palette.Fore, beam: true},
		}},
	} {
		p := &pane{cols: gutter + len(work.Text)}
		p.rows, p.state = []*outline.Node{work}, []string{c.mode}
		if got := p.line(0).runs; !slices.Equal(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.mode, got, c.want)
		}
	}
}
