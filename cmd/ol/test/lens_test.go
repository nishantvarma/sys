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
		{"render", "note", "view"},
		{"render program", "program", "program"},
	} {
		l := open(t, top, "note", strings.Fields(c.args)...)
		on := func() string { return l.short(l.last().Tree.Text) }
		walk(t, on, []step{
			{c.args, nil, c.first},
			{c.args + ", as cur goes", l.set("view"), c.then},
		})
	}
}

// The render is of the note as ed holds it unsaved, the diff of the file as
// saved, and each says so.
func TestUnsaved(t *testing.T) {
	l := open(t, sys(t), "note:4")
	walk(t, l.tree, []step{
		{"the render, as ed holds it", l.hold("note",
			note+text("  to the program  key")), text(
			"- render 5: a note, by its parts",
			"+     row to the program   note:6",
			"+       para key   note:6",
			"+ render 7: a note, by its parts"+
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
// removed, a history its commits, any other its parts, and one that only
// says why it has none, nothing.
func TestTally(t *testing.T) {
	top := dirty(t)
	for _, c := range []struct{ at, lens, want string }{
		{"note", "render", text("render 5")},
		{"note", "diff", text("diff +2 −2")},
		{"note", "history", text("history 1")},
		// view is in no commit, and its history says so
		{"view", "history", text("history")},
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
	l := open(t, sys(t), "note", "inspect")
	opened := l.rows()
	walk(t, l.rows, []step{
		{"?", l.press("?"), text(
			"inspect — keys: esc closes",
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
			"c      make the row this",
			"d      the row's diff",
			"e      edit the row's line, in ed",
			"h      the row's history",
			"i      what the row is, and can do",
			"m      mark the row",
			"q      back to fm, or quit outside a frame",
			"r      the row's render",
			"y      copy the row's address",
			"]      the next of these",
			"[      the one before",
			"-      back to where you were",
			"?      help",
			"ESC    back to fm, in a frame",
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
	l := open(t, top, "view/note", "render")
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

// With no lens named ol shows the render, and Tab turns it to the diff, and
// back.
func TestTab(t *testing.T) {
	l := open(t, sys(t), "note")
	walk(t, l.says, []step{
		{"the render", nil, text("render 5: a note, by its parts")},
		{"the diff", l.press("TAB"), text(
			"diff: the repository's changes, as git says them")},
		{"and back", l.press("TAB"), text(
			"render 5: a note, by its parts")},
	})
}

// In a slot of a frame, here view, Tab runs fr tab last, and q, left and
// esc run fr tab fm, told the slot; but esc to what X asks is only no.
func TestFrame(t *testing.T) {
	top := dirty(t)
	t.Setenv("FR", "view")
	for _, c := range []struct{ keys, want string }{
		{"TAB", text("view fr tab last")},
		{"q", text("view fr tab fm")},
		{"LEFT", text("view fr tab fm")},
		{"ESC", text("view fr tab fm")},
		{"X ESC ESC", text("view fr tab fm")},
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
	l := open(t, sys(t), "note", "render")
	walk(t, all(l.says, l.cur, l.copied, l.ran), []step{
		{"y", l.on("note:4", "y"), text(
			"- render 5: a note, by its parts",
			"+ render 5: copied note:4",
			"- clipboard: ",
			"+ clipboard: note:4")},
		{"c", l.press("c"), text(
			"- render 5: copied note:4",
			"- cur: note",
			"+ render 5: this: note:4",
			"+ cur: note:4")},
		{"m", l.press("m"), text(
			"- render 5: this: note:4",
			"+ render 5: marked note:4",
			"  clipboard: note:4",
			"+ m note:4")},
		{"i", l.press("i"), text(
			"- render 5: marked note:4",
			"+ inspect 12: its verbs, as c says them")},
		{"r", l.press("r"), text(
			"- inspect 12: its verbs, as c says them",
			"+ render 5: a note, by its parts")},
		{"h", l.press("h"), text(
			"- render 5: a note, by its parts",
			"+ history 1: the commits that touched it"+
				", as git says them")},
		{"d, on a commit", l.press("d"), text(
			"- history 1: the commits that touched it"+
				", as git says them",
			"- cur: note:4",
			"+ diff +6 −0: what the commit changed"+
				", as git says it",
			"+ cur: sys:c5cc061506fb11dbe0a775c3d722bd21"+
				"c3fd812c")},
	})
}

// ] and [ walk these, the lens going to each as the same lens.
func TestWalk(t *testing.T) {
	stubs(t)
	l := open(t, sys(t), "note", "inspect")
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
			"- inspect 12: its verbs, as c says them",
			"+ inspect 12: that was the last of these")},
		{"[", l.press("["), text(
			"- inspect 12: that was the last of these",
			"- cur: program",
			"- head: - note",
			"+ inspect 12: its verbs, as c says them",
			"+ cur: note",
			"+ head: - program")},
		{"-", l.press("-"), text(
			"- cur: note",
			"- head: - program",
			"+ cur: program",
			"+ head: - note")},
	})
}

// Outside a frame a lens named has no tabs to turn, left and esc stay in
// it, and q ends it.
func TestAlone(t *testing.T) {
	l := open(t, sys(t), "note", "render")
	walk(t, l.says, []step{
		{"Tab", l.press("TAB"), text(
			"render 5: no tabs outside a frame")},
		{"left and esc", l.press("LEFT", "ESC"), text(
			"render 5: a note, by its parts")},
		{"q", l.press("q"), text("render 5: the lens ended")},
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
	l := open(t, folder(t, "view", view), "02-holds/program", "render")
	l.press("FOCUS")()
	walk(t, all(l.cur, l.says), []step{
		{"a move to a place that is no row", l.head("", "01-messages"),
			text("- cur: 02-holds/program", "+ cur: 01-messages")},
		{"a move to a line", l.on("02-holds/program:1"), text(
			"- cur: 01-messages",
			"+ cur: 02-holds/program:1")},
		{"c on its file", l.head("c", "02-holds/program"), text(
			"cur: 02-holds/program",
			"render 1: this: program")},
		{"on the folder of that", l.head("c", "02-holds"), text(
			"cur: 02-holds",
			"render 4: this: 02-holds")},
		{"on the one above", l.head("c", "."), text(
			"cur: view",
			"render 8: this: view")},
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
	l = open(t, top, "note", "history")
	walk(t, all(l.ran, l.cur, l.says), []step{
		{"c on one gone", l.head("c", "gone"), text(
			"- history 2: the commits that touched it"+
				", as git says them",
			"+ history 2: gone: gone")},
		{"enter, the cursor on a commit", l.head("ENTER", "."), text(
			"+ click sys",
			"- history 2: gone: gone",
			"+ history 2: the commits that touched it"+
				", as git says them")},
		{"c there", l.head("c", "."), text(
			"- cur: note",
			"- history 2: the commits that touched it"+
				", as git says them",
			"+ cur: sys",
			"+ history 4: this: sys")},
	})
	l = open(t, top, "program", "render", "note")
	walk(t, all(l.cur, l.says), []step{
		{"c, the lens given note", l.head("c", "."), text(
			"cur: program",
			"render 8: this: sys")},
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
	l := open(t, sys(t), "note", "render")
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
