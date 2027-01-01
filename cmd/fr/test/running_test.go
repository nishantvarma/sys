package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunning: what runs on a desk is a noun, and takes the words that a file
// takes: r shows it, beside the name with the eye, or prints it into a pipe, o
// goes to it, p types in it, t starts it, by the desk's tools and not a
// script's, x puts it in another group, or out of its own, X takes its line
// away, or a group whole, and i says all that. Only o and x take the eye
// along. Where a program runs, p and X go on only at a y, X of a line of the
// desk too, and the desk that was is in gone. A name that has not run yet is
// one too, and to show it starts it.
func TestRunning(t *testing.T) {
	h := hosted(t)
	scripts(t, h.bin, "X", "c", "choice", "each", "i", "lens", "nouns",
		"o", "p", "r", "running", "s", "seek", "t", "take",
		"unsaved", "written", "x")
	plant(t, filepath.Dir(h.bin), map[string]string{"cmd/fr/desk": "fm\n"})
	h.open(work)
	below := h.pane("shell/1")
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
		{say("p %1 echo hi"), lines("%1", "$ echo hi")},
		{say("echo | p %1"), lines("%1", "$ echo hi", "hi",
			"$")},
		{say("r %1"), lines("$ echo hi", "hi", "$ ", "$ echo hi",
			"hi", "$")},
		{say("echo clear | p %1"), lines("%1", "$")},
		{say("p %bash ls"), lines("%1", "$ ls")},
		{say("d %1"), lines("d: it runs, and is no file: %1",
			"$ ls")},
		{say("p shell ls"), lines("p: it names nothing: shell",
			"$ ls")},
		{say("i %1"), lines("bash runs in %1", "", "o  open",
			"e  edit", "r  read", "p  put", "y  copy", "x  move",
			"X  remove", "$ ls")},
	})
	const (
		sh    = "* " + shell
		given = `> view/edit [view edit read – ⛶ ×] "echo hi"`
		alone = `view/read [view read – ⛶ ×] "in view/read"`
		tag   = " [shell 1 2 + – ⛶ ×]"
		one   = "shell/1" + tag
		two   = "shell/2" + tag
	)
	grep, _ := exec.LookPath("grep")
	fm := "* " + fmCard
	read := text(fm, "> "+view("read"), sh, "- view/edit")
	asked := text(fm, "> "+alone, "* "+one, "- shell/2")
	out := text(fm, "* "+alone, "> 2 [2 + – ⛶ ×]", "- shell/1")
	shells := func(rows ...string) string { // the eye on one of them
		return text(append([]string{fm, "* " + alone}, rows...)...)
	}
	both := shells("> "+two+` "x %2"`, "- shell/1")
	desk := func() string { return said + h.held() }
	walk(t, desk, []step{
		// read has not run yet, and starts as it is shown
		{say("r %read"), text("r: view/read has not run yet") +
			laid},
		{say("i %read | head -n 1"), text(
			"nothing runs in %read") + laid},
		{say(typed("r %read")), text("> "+fmCard,
			"* "+view("read"), sh, "- view/edit")},
		{say("X %+"), text("X: + is on no line of the desk") +
			text("> "+fmCard, "* "+view("read"), sh,
				"- view/edit")},
		{say(typed("r " + note)), text("> "+fmCard,
			"* "+view("read"),
			sh, "- view/edit")},
		{say(typed("r %edit")), text("> "+fmCard,
			"* "+view("edit"), sh,
			"- view/read")},
		{say("o %read"), read},
		// the word read and the tab of that name
		{say("fr read read"), text("in view/read") + read},
		{say("p %read echo hi"), text("p: ol runs in %read") +
			read},
		{say("echo hi | p %read"), text("p: ol runs in %read") +
			read},
		{say("X %read"), text("X: nothing is removed") + read},
		{say("p %cat echo hi"), text("p: no one thing runs as %cat") +
			read},
		{say("o %edit"), text(fm, "> "+view("edit"), sh,
			"- view/read")},
		{say("echo y | p %edit echo hi"), text("%edit", fm, given, sh,
			"- view/read")},
		{say("echo y | X %edit"), text("> ed runs in %edit: close it?",
			fm, "> "+alone, sh)},
		{say("t %"), text("%2") + asked},
		{say("x %2"), text("x: move %2 to which group?") + asked},
		{say("x %2 shell"), text("x: it is no group: shell") + asked},
		{say("x %2 %7 %view"), text("x: no one thing runs as %7") +
			asked},
		{say("x %2 note %view"), text(
			"x: it is a file, and does not run: note") + asked},
		{say("x %2 %view"), text("%2", fm,
			"> view/2 [view read 2 + – ⛶ ×]", "* "+shell,
			"- view/read")},
		{say("x % desk"), text("%2") + out},
		{say("x %2 desk; tail -n 1 $(c -w desk)"), text("%2",
			"2  40,0 160x33  $SHELL") + out}, // it stays
		{say("x %shell %2 %view"), text("%view/shell", fm,
			"> view/2 [view read shell 2 + – ⛶ ×]",
			"- view/read", "- view/shell/1")},
		{say("x %view/shell desk; x %2 %shell"), text("%shell",
			"%2", fm,
			"* "+alone, "> "+two, "- shell/1")},
		{say("X %"), shells("> " + shell)},
		{say("X %7"), text("X: no one thing runs as %7") +
			shells("> "+shell)},
		{say("o $(t % 'which grep; cat')"), shells(fmt.Sprintf(
			"> %s %q", two, grep), "- shell/1")},
		// the key x on it, whose place is yours to type
		{say("c -x %2 x"), shells("> "+two+` "x %2"`, "- shell/1")},
		// a group goes whole, and a line of the desk as its name does
		{say("X %shell"), text("X: nothing is removed") + both},
		{say("echo n | X desk:7"), text("X: nothing is removed") +
			both},
		{say("s which desk | X"), text("X: nothing is removed") +
			both},
		{say("echo n | X desk"), text("X: nothing is removed") +
			both},
		{say("echo y | X %shell"), text(
			"> which runs in %shell: close it?", "> "+fmCard,
			"* "+alone)},
		{say("r gone/desk | p desk"), text("desk", "> "+fmCard,
			"* "+alone, fmt.Sprintf("* %s %q", two, grep))},
		{say("X desk:6"), text("gone/desk:6", "> "+fmCard, "* "+alone,
			fmt.Sprintf("* shell/2 [shell 2 – ⛶ ×] %q", grep))},
	})
}

// TestCalled: t calls what it starts as it is told, and makes a group; x has
// one alone called by a name that nothing has, and goes with it. Neither takes
// a name that is there.
func TestCalled(t *testing.T) {
	h := hosted(t)
	scripts(t, h.bin, "c", "each", "nouns", "running", "t", "unsaved", "x")
	h.open(work)
	said := ""
	say := func(sentence string) func() {
		return func() { said = h.say(sentence) }
	}
	const signs = " – ⛶ ×] "
	fm, edit := "* "+fmCard, "* "+view("edit")
	on := "> shell/%s [shell 1 %[1]s +" + signs + `""`
	built := text("> "+fmCard, edit, "* shell/1 [shell 1 build + – ⛶ ×]",
		"- shell/build")
	made := built + text("- sys/1")
	tests := text(fm, edit, fmt.Sprintf(on, "tests"), "- shell/1",
		"- sys/1")
	walk(t, func() string { return said + h.held() }, []step{
		{say("t %build 'cat | cat'"), text("%build") + built},
		{say("t %build cat"), text(
			"t: it is there already: %build") + built},
		{say("t %sys/"), text("%sys") + made},
		{say("t %sys/"), text("t: it is there already: %sys/") + made},
		{say("x %build %1 %tests"), text(
			"x: it is no group: %tests") + made},
		{say("x %build %edit"), text(
			"x: edit is no group for build") + made},
		{say("x %build %work"), text("%work", fm, edit,
			fmt.Sprintf(on, "work"), "- shell/1", "- sys/1")},
		{say("x %work %tests"), text("%tests") + tests},
		{say("x %shell %work"), text("x: \"work\" is no new name") +
			tests},
		{say("x %shell %run"), text("%run", fm, edit,
			"> run/tests [run 1 tests +"+signs+`""`, "- run/1",
			"- sys/1")},
		{say("x %tests %sys"), text("%tests", fm, edit,
			"> sys/tests [sys 1 tests +"+signs+`""`, "- run/1",
			"- sys/1")},
	})
}

// TestSaying: a name is found whatever is said of it besides, and its program
// is the word before its group. A group is what it shows, but to x, that
// moves it whole, and in another group it is found by its last name. %] and %[
// go round the group.
func TestSaying(t *testing.T) {
	h := hosted(t)
	scripts(t, h.bin, "running")
	os.Remove(filepath.Join(h.bin, "fr"))
	os.WriteFile(filepath.Join(h.bin, "fr"), []byte(text("#!/bin/sh",
		"echo '%edit: ed sys/view keys unsaved'",
		"echo '%read: ol sys/view'", "echo '%diff: ol sys/view'",
		"echo '%1: bash shell shown ended 2'", "echo '%2: vi shell'")),
		0o755)
	for _, c := range []struct{ name, want string }{
		{"%", lines("%edit", "edit", "sys/view", "ed")},
		{"%shell", lines("%shell", "1", "shell", "bash")},
		{"%view", lines("%sys/view", "edit", "sys/view", "ed")},
		{"%sys", lines("%sys", "edit", "sys/view", "ed")},
		{"%-", "x: nothing was shown before"},
		{"%]", lines("%read", "read", "sys/view", "ol")},
		{"%[", lines("%diff", "diff", "sys/view", "ol")},
		{"%vi", lines("%2", "2", "shell", "vi")},
	} {
		got := strings.TrimSpace(h.say("running x " + c.name))
		if got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// TestSaid: all that a terminal has said is a text: e gives it to ed, in the
// view's edit, at its last line, as a file by the terminal's name in a folder
// that is the user's alone.
func TestSaid(t *testing.T) {
	h := hosted(t)
	scripts(t, h.bin, "c", "e", "running")
	h.open(work)
	below := h.pane("shell/1")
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
	inEd := text("* "+fmCard, "> "+view("edit"), "* "+shell)
	walk(t, func() string { return said + h.held() }, []step{
		{say("e %1; c -a"), lines(folder+"/%1:2", inEd)},
		{say("cat $(c)"), lines("hi", "$ ", inEd)},
		{say("stat -c %a " + folder), lines("700", inEd)},
		{say("e %9"), lines("e: no one thing runs as %9", inEd)},
	})
}
