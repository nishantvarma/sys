package main

import (
	"image"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gioui.org/io/key"
)

// ? shows ed's keys as rows the view lays out, and esc gives the text back.
func TestHelp(t *testing.T) {
	stand(t, nil)
	v := alone(t, "ed", "-s", filepath.Join(folder(t), "arch.txt"))
	r, until, _ := drive(v, image.Pt(760, 560))
	walk(t, until, []step{
		{"ed drawn", nil, kindOf(v, " work  on one tree"), "text"},
		{"?", types(r, "?"), kindOf(v, "  0        line start"),
			"help"},
		{"esc", send(r, press(key.NameEscape, 0)),
			kindOf(v, " work  on one tree"), "text"},
	})
}

// kindOf is the kind of tree the program in v drew, once the window shows
// line among its rows.
func kindOf(v *window, line string) func() string {
	return func() string {
		p := v.s.order[0]
		if p.tree == nil || !holds(p, line) {
			return "no " + line + " in\n" +
				strings.Join(shows(p), "\n")
		}
		return p.tree.Kind
	}
}

// ` ? shows the frame's keys over it, and the next key closes them.
func TestFrameHelp(t *testing.T) {
	stand(t, nil)
	s, v := started(t, folder(t))
	r, until, _ := drive(v, image.Pt(1500, 800))
	row := func() string { return cursor(&s.panes["fm"].app) }
	// keys is a row of the frame's keys while they show; the rest are
	// the key table's (`cmd/gio/9-window/16-framekeys.go`)
	keys := func() string {
		rows := strings.Split(textOf(keyRows()), "\n")
		row := " ` o           the next pane"
		if !v.help || !slices.Contains(rows, row) {
			return ""
		}
		return "` o, the next pane"
	}
	walk(t, until, []step{
		{"fm drawn", nil, row, "page"},
		{"` ?", types(r, "`?"), keys, "` o, the next pane"},
		{"esc", send(r, press(key.NameEscape, 0)), keys, ""},
	})
}
