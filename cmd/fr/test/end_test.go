package test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestEnd: the face's end ends the frame, but for unsaved work or a command.
func TestEnd(t *testing.T) {
	h := hosted(t)
	keys := func(slot string, keys ...string) func() {
		return func() { h.keys(h.shown(slot), keys...) }
	}
	unsaved := func() {
		plant(t, filepath.Join(h.home, ".local/state/sys/unsaved"),
			map[string]string{h.window: text("note")})
	}
	walk(t, h.held, []step{{h.open, laid}})
	// held leaves out where a slot of one pane stands across: here, once,
	// the frame's top holds fm, then the view, as the layout has them
	same(t, "across the top", h.tm("list-panes", "-t", h.window, "-f",
		"#{pane_at_top}", "-F", "#{@slot}"), lines("fm", "view"))
	const tall = `*edit render [edit render] top bottom "in view edit"`
	// a frame laid out later has a terminal of another name
	as := func(n, held string) string {
		return strings.NewReplacer("%2", "%"+n, "[2 ", "["+n+" ").
			Replace(held)
	}
	walk(t, h.held, []step{
		{keys("fm", "C-d"), ""},
		{h.open, as("7", laid)},
		{keys("shell", "exit", "Enter"), text("eye: fm",
			`fm: *fm top bottom "in fm"`, "view: "+tall)},
		{func() { unsaved(); keys("fm", "C-d")() },
			text("eye: view", "view: "+tall)},
		{h.open, as("12", laid)},
		{keys("shell", "sleep 100", "Enter"),
			as("12", slots("fm", shell+" runs sleep", edit))},
		{keys("fm", "C-d"), text("plain", "eye: -",
			"-: top bottom runs sleep")},
	})
}
