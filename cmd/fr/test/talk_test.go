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
// are.
func TestTalk(t *testing.T) {
	needs(t, "9", "python3")
	h := hosted(t)
	scripts(t, h.bin, "c", "choice", "click", "each", "nouns", "p", "r",
		"running", "t", "take", "unsaved", "written")
	plant(t, h.dir, map[string]string{"sums.py": sums})
	h.open(work)
	said := ""
	say := func(sentence string) func() {
		return func() { said = h.say(sentence) }
	}
	python := func() string {
		var rows []string
		for _, l := range strings.Split(h.screen(
			h.pane("shell/2")), NL) {
			rows = append(rows, strings.TrimRight(l, " "))
		}
		return said + "eye: " + h.tm("display", "-p", "-t", h.window,
			"#{@name}") + NL + lines(rows...)
	}
	one := lines("eye: fm", ">>> a = [3, 4]")
	two := lines(one, ">>> sum(a)", "7")
	three := lines(two, ">>> def add(a, b):", "...     c = a + b",
		"...     return c", "...")
	walk(t, python, []step{
		{say("t % python3 -q; fr show %2"),
			lines("%2", "eye: fm", ">>>")},
		{say("r sums.py:1 | p %python3"), lines("%2", one, ">>>")},
		{say("click -a 'sum(a)'"), lines(two, ">>>")},
		{say("r sums.py:4,7 | p %python3"), lines("%2", three, ">>>")},
		{say("p %2 'add(3, 4)'"),
			lines("%2", three, ">>> add(3, 4)", "7", ">>>")},
		// it writes its history, and not as the test ends
		{say("p %python3 'exit()'"), lines("%2", three,
			">>> add(3, 4)", "7", ">>> exit()")},
	})
}

// TestHand: fr hand gives the first terminal its text as a paste, after a
// space, so that nothing in it runs, and the eye goes there, for Return. It
// starts where it has not run yet, and takes nothing where a program runs. A
// pane that you marked comes before it, and there the eye stays.
func TestHand(t *testing.T) {
	h := hosted(t)
	h.open("= _ | _ | _\n1  -  $SHELL\nfm\n2  -  $SHELL\n")
	said := ""
	hand := func(text string) func() {
		return func() { said = h.from("fm", "hand", text) }
	}
	// now is what fr said, who has the eye, and what stands at each prompt
	now := func() string {
		out := said + "eye: " + h.tm("display", "-p", "-t", h.window,
			"#{@name}")
		for _, name := range []string{"1", "2"} {
			if at := h.pane(name); at != "" {
				_, typed, _ := strings.Cut(h.screen(at), "$")
				out += NL + name + ":" + typed
			}
		}
		return out
	}
	fm := h.pane("fm")
	walk(t, now, []step{
		{hand("ls\n"), lines("eye: 1", "1:  ls")},
		{func() {
			h.keys(h.pane("1"), "C-u", "clear; sleep 100", "Enter")
			h.tm("select-pane", "-t", fm)
			hand("ls")()
		}, lines("fr: no shell at its prompt", "eye: fm", "1:")},
		{func() {
			h.from("fm", "go", "2")
			h.prompt(h.pane("2"))
			h.tm("select-pane", "-m", "-t", h.pane("2"))
			h.from("2", "go", "fm")
			hand("ls\n")()
		}, lines("eye: fm", "1:", "2:  ls")},
	})
}

// TestFills: a program that fills the screen takes no text, though what leads
// its pane is called as your shell is.
func TestFills(t *testing.T) {
	needs(t, "rc")
	h := hosted(t, "SHELL=/bin/sh")
	os.WriteFile(filepath.Join(h.bin, "full"), []byte(text("#!/bin/sh",
		`printf '\033[?1049h'`, "sleep 100")), 0o755)
	h.open(text("= _ | _", "fm", "log  full"))
	walk(t, func() string { return h.from("fm", "type", "log", "ls") },
		[]step{{func() {}, text("fr: full runs in log")}})
}
