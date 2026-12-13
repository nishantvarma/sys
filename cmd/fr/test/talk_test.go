package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
)

// sums is a python file: a value, a sum and a function.
var sums = text("a = [3, 4]", "sum(a)", "",
	"def add(a, b):", "    c = a + b", "", "    return c")

// TestTalk: a program that t started is there to be talked to. p, a pipe and a
// middle click run what they send it, unasked, and your keys stay where they
// are. %panel is the terminal below, whatever its name.
func TestTalk(t *testing.T) {
	needs(t, "9", "python3")
	h := hosted(t)
	scripts(t, h.bin, "c", "choice", "click", "each", "nouns", "p", "r",
		"running", "take", "t", "unsaved")
	os.Symlink(fr, filepath.Join(h.bin, "fr"))
	plant(t, h.dir, map[string]string{"sums.py": sums})
	h.open()
	said := ""
	say := func(sentence string) func() {
		return func() { said = h.say(sentence) }
	}
	python := func() string {
		p := h.tm("list-panes", "-a", "-f", "#{==:#{@talks},1}", "-F",
			"#{pane_id}")
		var rows []string
		for _, l := range strings.Split(h.screen(p), NL) {
			rows = append(rows, strings.TrimRight(l, " "))
		}
		return said + "eye: " + h.tm("display", "-p", "-t", h.window,
			"#{@slot}") + NL + lines(rows...)
	}
	one := lines("eye: fm", ">>> a = [3, 4]")
	two := lines(one, ">>> sum(a)", "7")
	three := lines(two, ">>> def add(a, b):", "...     c = a + b",
		"...     return c", "...")
	walk(t, python, []step{
		{say("t % python3 -q; fr tab show %6"),
			lines("%6", "eye: fm", ">>>")},
		{say("r sums.py:1 | p %python3"), lines("%6", one, ">>>")},
		{say("click -a 'sum(a)'"), lines(two, ">>>")},
		{say("r sums.py:4,7 | p %python3"), lines("%6", three, ">>>")},
		{say("p %panel 'add(3, 4)'"),
			lines("%6", three, ">>> add(3, 4)", "7", ">>>")},
	})
}
