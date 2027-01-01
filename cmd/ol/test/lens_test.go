package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/state"
)

// The lens itself, whatever it shows, in the order of its code: the thing it
// is on (2-thing), its tree (3-tree), its keys (7-keys) and its run (8-run).

// A lens is on the thing given, and stays; with none it is on cur, and goes
// where cur goes. Here cur is note, and then goes to view.
func TestThing(t *testing.T) {
	top := dirty(t)
	for _, c := range []struct{ args, first, then string }{
		{"read", "note", "view"},
		{"read program", "program", "program"},
	} {
		l := open(t, top, "note", strings.Fields(c.args)...)
		on := func() string { return l.short(l.last().Tree.Text) }
		walk(t, on, []step{
			{c.args, nil, c.first},
			{c.args + ", as cur goes", l.set("view"), c.then},
		})
	}
}

// Read is of the note as ed holds it unsaved, whatever another ed holds, the
// diff of the file as saved, and each says so.
func TestUnsaved(t *testing.T) {
	l := open(t, sys(t), "note:4")
	walk(t, l.tree, []step{
		{"another file, as an ed holds that", l.hold("notes/other",
			text("b")), ""},
		{"read, as ed holds it", l.hold("note",
			note+text("  to the program  key")), text(
			"- read 5: a note, by its parts",
			"+     row to the program   note:6",
			"+       para key   note:6",
			"+ read 7: a note, by its parts"+
				", as ed holds it unsaved")},
		{"the diff, as saved", l.press("TAB"), text(
			"outline sys",
			"  section no change since the last commit   last",
			"    commit c5cc061 (HEAD -> main, origin/main) the"+
				" folder   c5cc061",
			"diff: the repository's changes, as git says them"+
				", of the file as saved")},
	})
}

// A lens says its name, then how much it holds: a diff its lines added and
// removed, hist its commits, any other its parts, and one that only says why
// it has none, nothing.
func TestTally(t *testing.T) {
	top := dirty(t)
	for _, c := range []struct{ at, lens, want string }{
		{"note", "read", text("read 5")},
		{"note", "diff", text("diff +2 −2")},
		{"note", "hist", text("hist 1")},
		// view is in no commit, and hist says so
		{"view", "hist", text("hist")},
	} {
		l := open(t, top, c.at, c.lens)
		same(t, c.lens+" "+c.at, l.drew(), c.want)
	}
}

// e runs e on the row's line, or on the first line of the hunk for a line
// removed, or says why not.
func TestEdit(t *testing.T) {
	top := dirty(t)
	stubs(t, "e")
	l := open(t, top, "note", "diff")
	walk(t, all(l.ran, l.says), []step{
		{"a line", l.on("note:5", "e"), text(
			"+ e note:5")},
		{"a line removed", l.on("unstaged#note@2.4", "e"), text(
			"  e note:5",
			"+ e note:2")},
		{"a section", l.on("unstaged", "e"), text(
			"- diff +2 −2: the repository's changes"+
				", as git says them",
			"+ diff +2 −2: no text to edit here")},
	})
}

// ? lists the keys, the view's, then the lens's own, then every lens's, but
// one the lens binds itself, ENTER here, once; and esc gives the lens back.
func TestHelp(t *testing.T) {
	stubs(t)
	l := open(t, sys(t), "note", "info")
	opened := l.rows()
	walk(t, l.rows, []step{
		{"?", l.press("?"), text(
			"info — keys: esc closes",
			"g      first row ◂",
			"G      last row",
			"j      down",
			"k      up",
			"PGUP   page up",
			"PGDN   page down",
			"/      search",
			"n      next match",
			"N      prev match",
			"ENTER  run the verb the row names"+
				"; else open what it names",
			"p      its name, at the prompt",
			"y      its address, on the clipboard",
			"c      make the row this",
			"d      the row's diff",
			"e      edit the row's line, in ed",
			"h      the row's history",
			"i      what the row is, and can do",
			"m      mark the row",
			"q      back to fm, or quit",
			"r      the row's parts",
			"!      run the row, if it is a program",
			"]      the next of these",
			"[      the one before",
			"-      back to where you were",
			"?      help",
			"ESC    back to fm",
			"TAB    the lens before, or with none the next")},
		{"esc", l.press("ESC"), opened},
	})
}

// Enter hands click the row's place, or the word clicked; or the file
// beside the note that the word, or the start of the row, names. A click makes
// its row this first, though the lens has not the eye, and a move does not.
func TestOpen(t *testing.T) {
	top := folder(t, "sys", map[string]string{
		"view/term.go": term["term.go"],
		"view/note": note +
			text("1. `term.go` the view on a terminal")})
	stubs(t, "click")
	l := open(t, top, "view/note", "read")
	walk(t, all(l.ran, l.cur), []step{
		{"a row's place", l.on("view/note:4", "ENTER"), text(
			"+ click view/note:4")},
		{"a word", l.click("view/note:5", "draw"), text(
			"- cur: view/note",
			"+ click draw",
			"+ cur: view/note:5")},
		{"a word's file", l.click("view/note:5", "term.go"), text(
			"  click draw",
			"+ click view/term.go")},
		{"a row's file", l.on("view/note:6", "ENTER"), text(
			"  click view/term.go",
			"+ click view/term.go")},
	})
}

// Right, where the view has nothing more to show of a row, does what o does
// there: a line opens, and so does the file that a row names. On a commit it
// is d, which shows what that changed, in hist and in the diff.
func TestIn(t *testing.T) {
	top := sys(t)
	stubs(t, "click")
	l := open(t, folder(t, "sys", map[string]string{
		"view/term.go": term["term.go"],
		"view/note": note +
			text("1. `term.go` the view on a terminal")}),
		"view/note", "read")
	walk(t, l.ran, []step{
		{"a line", l.on("view/note:4", "RIGHT"), text(
			"+ click view/note:4")},
		{"a row's file", l.on("view/note:6", "RIGHT"), text(
			"  click view/note:4",
			"+ click view/term.go")},
	})
	stubs(t, "click")
	l = open(t, folder(t, "sys", term), "term.go", "read")
	walk(t, l.ran, []step{{"a func", l.on("term.go:6", "RIGHT"),
		text("+ click term.go:6")}})
	changed := text("diff +6 −0: what the commit changed" +
		", as git says it")
	for _, lens := range []string{"hist", "diff"} {
		l = open(t, top, ".", lens)
		walk(t, l.says, []step{{lens, l.on("c5cc061", "RIGHT"),
			changed}})
	}
}

// A right click on a word that names nothing says so, till the next key.
func TestNothing(t *testing.T) {
	stubs(t)
	l := open(t, sys(t), "note:4", "read")
	walk(t, l.says, []step{
		{"a word", l.click("note:5", "draw"), text(
			"read 5: no object")},
		{"a move", l.on("note:4", "c"), text("read 5: this: note:4")},
	})
}

// With no lens named ol shows read, and Tab turns it to the diff, and back.
func TestTab(t *testing.T) {
	l := open(t, sys(t), "note")
	walk(t, l.says, []step{
		{"read", nil, text("read 5: a note, by its parts")},
		{"the diff", l.press("TAB"), text(
			"diff: the repository's changes, as git says them")},
		{"and back", l.press("TAB"), text(
			"read 5: a note, by its parts")},
	})
}

// On a desk, here as view/diff, Tab runs fr show -, and q, left and esc run fr
// go fm, from that name; but esc to what X asks is only no.
func TestDesk(t *testing.T) {
	top := dirty(t)
	t.Setenv("FR", "view/diff")
	for _, c := range []struct{ keys, want string }{
		{"TAB", text("view/diff fr show -")},
		{"q", text("view/diff fr go fm")},
		{"LEFT", text("view/diff fr go fm")},
		{"ESC", text("view/diff fr go fm")},
		{"X ESC ESC", text("view/diff fr go fm")},
	} {
		stubs(t, "fr")
		l := open(t, top, "note", "diff")
		walk(t, l.ran, []step{
			{c.keys, l.press(strings.Fields(c.keys)...), c.want}})
	}
}

// A verb's letter does it to the row, in every lens: r, d, h and i show it,
// here in place, c makes it this, y copies its address, and m keeps it.
func TestLetters(t *testing.T) {
	stubs(t, "m")
	l := open(t, sys(t), "note", "read")
	walk(t, all(l.says, l.cur, l.copied, l.ran), []step{
		{"y", l.on("note:4", "y"), text(
			"- read 5: a note, by its parts",
			"+ read 5: copied note:4",
			"- clipboard: ",
			"+ clipboard: note:4")},
		{"c", l.press("c"), text(
			"- read 5: copied note:4",
			"- cur: note",
			"+ read 5: this: note:4",
			"+ cur: note:4")},
		{"m", l.press("m"), text(
			"- read 5: this: note:4",
			"+ read 5: marked note:4",
			"  clipboard: note:4",
			"+ m note:4")},
		{"i", l.press("i"), text(
			"- read 5: marked note:4",
			"+ info 12: its verbs, as c says them")},
		{"r", l.press("r"), text(
			"- info 12: its verbs, as c says them",
			"+ read 5: a note, by its parts")},
		{"h", l.press("h"), text(
			"- read 5: a note, by its parts",
			"+ hist 1: the commits that touched it"+
				", as git says them")},
		{"d, on a commit", l.press("d"), text(
			"- hist 1: the commits that touched it"+
				", as git says them",
			"- cur: note:4",
			"+ diff +6 −0: what the commit changed"+
				", as git says it",
			"+ cur: sys:c5cc061506fb11dbe0a775c3d722bd21"+
				"c3fd812c")},
	})
}

// ! runs the row's program in a terminal that waits, from a list as from info,
// and of no other row.
func TestRun(t *testing.T) {
	stubs(t, "spawn", "pause")
	top := folder(t, "sys", map[string]string{"note": note,
		"build": text("#!/bin/sh", `echo built >>"$ASKED"`)})
	os.Chmod(filepath.Join(top, "build"), 0o755)
	l := open(t, top, "note", "read")
	at := l.state("marks")
	state.Put(at, []byte(text(top+"/note", top+"/build")))
	state.Write(l.state("cur/none"), at)
	settle(func() bool { return strings.Contains(l.tree(), "build") })
	ran := text("built", "pause")
	walk(t, l.ran, []step{
		{"a note", l.on("note", "!"), ""},
		{"a program", l.on("build", "!"), ran},
	})
	l = open(t, top, "", "info", "build")
	walk(t, l.ran, []step{{"in info", l.press("!"), text(
		"  pause", "+ built", "+ pause")}})
}

// ] and [ walk these, the lens going to each as the same lens.
func TestWalk(t *testing.T) {
	stubs(t)
	l := open(t, sys(t), "note", "info")
	at := l.state("these/none")
	os.MkdirAll(filepath.Dir(at), 0o755)
	os.WriteFile(at, []byte(text(filepath.Join(l.dir, "note"),
		filepath.Join(l.dir, "program"))), 0o644)
	walk(t, all(l.says, l.cur, l.was), []step{
		{"]", l.press("]"), text(
			"- cur: note",
			"- head: ",
			"+ cur: program",
			"+ head: - note")},
		{"] at the end", l.press("]"), text(
			"- info 12: its verbs, as c says them",
			"+ info 12: that was the last of these")},
		{"[", l.press("["), text(
			"- info 12: that was the last of these",
			"- cur: program",
			"- head: - note",
			"+ info 12: its verbs, as c says them",
			"+ cur: note",
			"+ head: - program")},
		{"-", l.press("-"), text(
			"- cur: note",
			"- head: - program",
			"+ cur: program",
			"+ head: - note")},
	})
}

// Off a desk a lens named has nothing before it to show, left and esc stay in
// it, and q ends it, as it does on a desk that has no fm.
func TestAlone(t *testing.T) {
	stubs(t, "fr")
	l := open(t, sys(t), "note", "read")
	walk(t, l.says, []step{
		{"Tab", l.press("TAB"), text("read 5: only on a desk")},
		{"left and esc", l.press("LEFT", "ESC"), text(
			"read 5: a note, by its parts")},
		{"q", l.press("q"), text("read 5: the lens ended")},
	})
	t.Setenv("FR", "nofm")
	l = open(t, sys(t), "note", "read")
	walk(t, l.says, []step{
		{"esc", l.press("ESC"), text(
			"read 5: a note, by its parts")},
		{"q", l.press("q"), text("read 5: the lens ended")},
	})
}

// A lens draws once for a change, though its own write to cur wakes it, and
// not at all where nothing it shows has changed.
func TestDraws(t *testing.T) {
	l := open(t, dirty(t), "note", "diff")
	l.press("FOCUS")()
	walk(t, l.drew, []step{
		{"a move draws once", l.on("note:5"), text(
			"  diff +2 −2",
			"+ diff +2 −2")},
		{"so does a save", l.sh(
			`echo "  to the program  key" >>note`), text(
			"  diff +2 −2",
			"+ diff +3 −2")},
		{"a save of the same draws nothing", l.sh("touch note"), ""},
	})
}

// The lens ends as its view goes, though it asks or shows its help.
func TestGone(t *testing.T) {
	top := dirty(t)
	for _, key := range []string{"j", "X", "?"} {
		l := open(t, top, "note", "diff")
		walk(t, l.says, []step{{key + ", and the view goes", func() {
			l.press(key)()
			l.in.Close()
		}, text("diff +2 −2: the lens ended")}})
	}
}

// A part of the head's path is a noun, as a row is: c makes it this, the lens
// going there too, and enter opens it, whatever commit the cursor is on. A
// part that is a row is that row, one gone is none, and a lens given its thing
// goes there alone.
func TestHead(t *testing.T) {
	stubs(t, "click")
	l := open(t, folder(t, "view", view), "02-holds/program", "read")
	l.press("FOCUS")()
	walk(t, all(l.cur, l.says), []step{
		{"a move to a place that is no row", l.head("", "01-messages"),
			text("- cur: 02-holds/program", "+ cur: 01-messages")},
		{"a move to a line", l.on("02-holds/program:1"), text(
			"- cur: 01-messages",
			"+ cur: 02-holds/program:1")},
		{"c on its file", l.head("c", "02-holds/program"), text(
			"cur: 02-holds/program",
			"read 1: this: program")},
		{"on the folder of that", l.head("c", "02-holds"), text(
			"cur: 02-holds",
			"read 4: this: 02-holds")},
		{"on the one above", l.head("c", "."), text(
			"cur: view",
			"read 8: this: view")},
	})
	walk(t, all(l.ran, l.rows), []step{
		{"enter on one that is a row", l.head("ENTER", "01-messages"),
			text(
				"- this: view",
				"+ click 01-messages",
				"+ a folder, by its entries",
				"- messages",
				"+ messages ◂")},
	})
	top := merged(t)
	stubs(t, "click", "git")
	l = open(t, top, "note", "hist")
	walk(t, all(l.ran, l.cur, l.says), []step{
		{"c on one gone", l.head("c", "gone"), text(
			"- hist 2: the commits that touched it"+
				", as git says them",
			"+ hist 2: gone: gone")},
		{"enter, the cursor on a commit", l.head("ENTER", "."), text(
			"+ click sys",
			"- hist 2: gone: gone",
			"+ hist 2: the commits that touched it"+
				", as git says them")},
		{"c there", l.head("c", "."), text(
			"- cur: note",
			"- hist 2: the commits that touched it"+
				", as git says them",
			"+ cur: sys",
			"+ hist 4: this: sys")},
	})
	l = open(t, top, "program", "read", "note")
	walk(t, all(l.cur, l.says), []step{
		{"c, the lens given note", l.head("c", "."), text(
			"cur: program",
			"read 8: this: sys")},
	})
}

// A move says the row's place to cur, for ed beside it to go there, while
// the lens has the eye; a row that names no place says nothing.
func TestCur(t *testing.T) {
	l := open(t, dirty(t), "note", "diff")
	walk(t, l.cur, []step{
		{"a line, before the eye comes", l.on("note:4", "FOCUS"), ""},
		{"a line", l.on("note:5"), text("cur: note:5")},
		{"a line removed", l.on("unstaged#note@2.4"), ""},
		{"a file, and the eye goes", l.on("program", "BLUR"), text(
			"cur: program")},
		{"a file, after the eye went", l.on("note"), ""},
	})
}

// Where you were stands in the head, and changes there though the tree stays,
// as when this goes on within the text.
func TestWas(t *testing.T) {
	l := open(t, sys(t), "note", "read")
	walk(t, all(l.cur, l.was), []step{
		{"c note:5, from line 4", func() {
			state.Write(l.state("prev/none"),
				filepath.Join(l.dir, "note:4"))
			l.set("note:5")()
		}, text(
			"- cur: note",
			"- head: ",
			"+ cur: note:5",
			"+ head: - note:4")},
	})
}

// -p writes the lens's tree once, as text, and ends.
func TestPrint(t *testing.T) {
	top := sys(t)
	sh(t, top, "chmod +x program")
	for _, c := range []struct{ arg, want string }{
		// a part a line, first its address, all its lines in it
		{"note", text(
			"note:1: view: a program and its view",
			"note:3,5: Messages",
			"note:4:   plain data, a line each",
			"note:5:   to the view",
			"note:5:     draw, ask")},
		// an id is from the folder ol runs in, past a # too
		{"diff", text(
			"unstaged: unstaged",
			"program:   M program",
			"unstaged#program.1:     old mode 100644",
			"unstaged#program.2:     new mode 100755")},
		// a pronoun is what c says it is, here a folder
		{"gone", text("ol: an empty folder", "exit status 1")},
		// a thing not there says why, by its whole path, and fails
		{"nowhere", text(
			"ol: stat ./nowhere: no such file or directory",
			"exit status 1")},
	} {
		out, err := command(top, t.TempDir(),
			"-p", c.arg).CombinedOutput()
		got := strings.ReplaceAll(string(out), top, ".")
		if err != nil {
			got += err.Error() + NL
		}
		same(t, "ol -p "+c.arg, got, c.want)
	}
}

// A part ends where it does in the text as ed holds it, not as it was saved.
func TestPrintHeld(t *testing.T) {
	l := &lens{t: t, dir: sys(t), home: t.TempDir()}
	l.hold("note", note+text("  to the program", "    key", "    copy"))()
	out, _ := command(l.dir, l.home, "-p", "note").Output()
	same(t, "ol -p note", string(out), text(
		"note:1: view: a program and its view",
		"note:3,8: Messages",
		"note:4:   plain data, a line each",
		"note:5:   to the view",
		"note:5:     draw, ask",
		"note:6,8:   to the program",
		"note:7,8:     key copy"))
}
