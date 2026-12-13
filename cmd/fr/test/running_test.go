package test

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRunning: what runs in a frame is a noun, and takes the words that a file
// takes: r shows it, or prints it into a pipe, o goes to it, p types in it, t
// starts it, x moves it beside another, X closes it and i says
// all that. Only o takes the eye along. Where a program runs, p and X go on
// only at a y.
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
		{say("p %shell echo hi"), lines("%shell", "$ echo hi")},
		{say("echo | p %shell"), lines("%shell", "$ echo hi", "hi",
			"$")},
		{say("r %shell"), lines("$ echo hi", "hi", "$", "$ echo hi",
			"hi", "$")},
		{say("echo clear | p %shell"), lines("%shell", "$")},
		{say("p %bash ls"), lines("%shell", "$ ls")},
		{say("p shell ls"), lines("p: it names nothing: shell",
			"$ ls")},
		{say("i %shell"), lines("bash runs in %shell", "",
			"o  open    go to it",
			"p  put     type in it",
			"r  read    show it, or into a pipe print "+
				"what it said",
			"x  move    beside another, or with none alone",
			"X  remove  close it", "$ ls")},
	})
	const (
		given = `*edit render [edit render] top "echo hi"`
		alone = `*render top "in view render"`
		one   = "*shell %7 [1 2 + ×] bottom"
		two   = "shell *%7 [1 2 + ×] bottom"
		both  = "*shell *%7 [1 2 + ×] bottom right"
	)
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
		{say("p %cat echo hi"), lines("no one thing runs as %cat",
			slots("view", shell, render))},
		{say(typed("r %edit")), slots("view", shell, edit)},
		{say("echo y | p %edit echo hi"), lines("%edit",
			slots("view", shell, given))},
		{say("echo y | X %edit"), lines(
			"> cat runs in %edit: close it?",
			slots("view", shell, alone))},
		{say("t %"), lines("%7", slots("view", one, alone))},
		{say("x %7 %"), lines("x: %7 and %render are in two slots",
			slots("view", one, alone))},
		{say("x %7 %shell"), lines("%7", slots("view", both, alone))},
		{say("x %7"), lines("%7", slots("view", two, alone))},
		{say("o %7"), slots("shell", two, alone)},
		{say("o %next"), slots("shell", one, alone)},
		{say("o %previous"), slots("shell", two, alone)},
		{say("o %-"), slots("shell", one, alone)},
		{say("o %-"), slots("shell", two, alone)},
		{say("X %"), slots("shell", shell, alone)},
		{say("X %7"), lines("no one thing runs as %7",
			slots("shell", shell, alone))},
	})
}
