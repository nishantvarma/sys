package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunning: what runs in a frame is a noun, and takes the words that a file
// takes: r shows it, beside the tab with the eye, or prints it into a pipe, o
// goes to it, p types in it, t starts it, by its frame's tools and not a
// script's, x shows it alone or with others, X closes it and i says all that.
// Its label is a name too. Only o takes the eye along. Where a program runs, p
// and X go on only at a y.
func TestRunning(t *testing.T) {
	h := hosted(t)
	scripts(t, h.bin, "X", "c", "choice", "each", "i", "lens", "nouns",
		"o", "p", "r", "running", "t", "take", "unsaved", "x")
	os.Symlink(fr, filepath.Join(h.bin, "fr"))
	h.open()
	below := h.shown("shell")
	h.keys(below, "PS1='$ '; clear", "Enter")
	if !settle(func() bool { return h.screen(below) == "$" }) {
		t.Fatalf("the shell shows no prompt: %s", h.screen(below))
	}
	note := filepath.Join(h.home, "note")
	os.WriteFile(note, []byte(text("Messages")), 0o644)
	said := ""
	say := func(sentence string) func() {
		return func() { said = h.say(sentence) }
	}
	screen := func() string { return said + h.screen(below) }
	walk(t, screen, []step{
		{say("p %2 echo hi"), lines("%2", "$ echo hi")},
		{say("echo | p %2"), lines("%2", "$ echo hi", "hi",
			"$")},
		{say("r %2"), lines("$ echo hi", "hi", "$", "$ echo hi",
			"hi", "$")},
		{say("echo clear | p %2"), lines("%2", "$")},
		{say("p %bash ls"), lines("%2", "$ ls")},
		{say("p shell ls"), lines("p: it names nothing: shell",
			"$ ls")},
		{say("i %2"), lines("bash runs in %2", "",
			"e  edit    all it has said, in ed",
			"o  open    go to it",
			"p  put     type in it",
			"r  read    show it, or into a pipe print "+
				"what it said",
			"x  move    alone in its slot, or with "+
				"others you name",
			"X  remove  close it", "$ ls")},
	})
	const (
		given = `*edit render [edit render] top "echo hi"`
		alone = `*render top "in view render"`
		one   = "*%2 %7 [2 7 + ×] bottom"
		two   = "%2 *%7 [2 7 + ×] bottom"
		log   = "%2 *%7 [2 7 log + ×] bottom"
		both  = "*%2 *%7 [2 7 + ×] bottom right"
	)
	grep, _ := exec.LookPath("grep")
	frame := func() string { return said + h.held() }
	walk(t, frame, []step{
		{say(typed("r " + note)), slots("fm", shell, render)},
		{say(typed("r %edit")), slots("fm", shell, edit)},
		{say(typed("r %render")), slots("fm", shell, render)},
		{say("o %render"), slots("view", shell, render)},
		{say("p %render echo hi"), lines("p: cat runs in %render",
			slots("view", shell, render))},
		{say("echo hi | p %render"), lines("p: cat runs in %render",
			slots("view", shell, render))},
		{say("X %render"), lines("X: nothing is removed",
			slots("view", shell, render))},
		{say("p %cat echo hi"), lines("p: no one thing runs as %cat",
			slots("view", shell, render))},
		{say("x %edit"), lines("%edit", slots("view", shell, edit))},
		{say("echo y | p %edit echo hi"), lines("%edit",
			slots("view", shell, given))},
		{say("echo y | X %edit"), lines(
			"> cat runs in %edit: close it?",
			slots("view", shell, alone))},
		{say("t %"), lines("%7", slots("view", one, alone))},
		{say("x %7 %"), lines("%7 and render are in two slots",
			slots("view", one, alone))},
		{say("x %7 %2"), lines("%7", slots("view", both, alone))},
		{say("x %7"), lines("%7", slots("view", two, alone))},
		{say("fr label %7 log"), slots("view", log, alone)},
		{say("o %log"), slots("shell", log, alone)},
		{say("fr label %7"), slots("shell", two, alone)},
		{say(typed("r %2")), slots("shell", both, alone)},
		{say("x %"), lines("%7", slots("shell", two, alone))},
		{say("o %next"), slots("shell", one, alone)},
		{say("o %previous"), slots("shell", two, alone)},
		{say("o %-"), slots("shell", one, alone)},
		{say("o %-"), slots("shell", two, alone)},
		{say("X %"), slots("shell", shell, alone)},
		{say("X %7"), lines("X: no one thing runs as %7",
			slots("shell", shell, alone))},
		{say("o $(t % 'command -v grep; cat')"), slots("shell",
			`%2 *%11 [2 11 + ×] bottom "`+grep+`"`, alone)},
	})
}

// TestSaid: all that a terminal has said is a text: e gives it to ed, in the
// view's edit tab, at its last line, as a file by the terminal's name in a
// folder that is the user's alone.
func TestSaid(t *testing.T) {
	h := hosted(t)
	scripts(t, h.bin, "c", "e")
	os.Symlink(fr, filepath.Join(h.bin, "fr"))
	h.open()
	below := h.shown("shell")
	h.keys(below, "PS1='$ '; clear; echo hi", "Enter")
	if !settle(func() bool {
		return h.screen(below) == lines("hi", "$")
	}) {
		t.Fatalf("the shell has not said hi: %s", h.screen(below))
	}
	folder := strings.TrimSpace(h.say("c -w said"))
	said := ""
	say := func(sentence string) func() {
		return func() { said = h.say(sentence) }
	}
	inEd := slots("view", shell, edit)
	walk(t, func() string { return said + h.held() }, []step{
		{say("e %2; c -a"), lines(folder+"/%2:2", inEd)},
		{say("cat $(c)"), lines("hi", "$", inEd)},
		{say("stat -c %a " + folder), lines("700", inEd)},
		{say("e %9"), lines("e: no one thing runs as %9", inEd)},
	})
}
