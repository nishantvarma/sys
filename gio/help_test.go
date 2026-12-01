package main

import (
	"image"
	"path/filepath"
	"strings"
	"testing"

	"gioui.org/io/key"
)

// ? shows ed's keys as rows the view lays out, and esc gives the text back.
func TestHelp(t *testing.T) {
	stand(t, nil)
	v := alone(t, "ed", "-s", filepath.Join(folder(t), "arch.txt"))
	r, until, _ := drive(v, image.Pt(760, 560))
	p := v.s.order[0]
	esc := send(r, press(key.NameEscape, 0))
	for _, c := range []struct {
		what string
		do   func()
		kind string // of what ed drew
		line string // one the window draws
	}{
		{"ed drawn", nil, "text", "   1  work  on one tree"},
		{"?", types(r, "?"), "help", "  5  0      line start"},
		{"esc", esc, "text", "   1  work  on one tree"},
	} {
		if c.do != nil {
			c.do()
		}
		if !until(func() bool {
			return p.tree != nil && p.tree.Kind == c.kind &&
				holds(p, c.line)
		}) {
			t.Fatalf("%s: drawn\n%s\nwant %s holding %q", c.what,
				strings.Join(shows(p), "\n"), c.kind, c.line)
		}
	}
}
