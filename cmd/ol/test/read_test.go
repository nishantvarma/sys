package test

import (
	"fmt"
	"maps"
	"os"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/state"
	"sys/lib/tree"
)

// Read: a file, by the reader for its kind; then a folder, as it is read and
// read again, what it leaves out, and where it stops.

// A file is read by the reader for its kind, which its name says, or for a
// script its text.
func TestKinds(t *testing.T) {
	files := map[string]string{
		"note":   note,
		"new.go": text("package term", "", "func New() *Term {"),
	}
	maps.Copy(files, term)
	top := folder(t, "sys", files)
	for _, c := range []struct{ at, want string }{
		// a note, by its parts
		{"note", text(
			"outline note",
			"  title view: a program and its view   note:1",
			"  section Messages   note:3",
			"    para plain data, a line each   note:4",
			"    row to the view   note:5",
			"      para draw, ask   note:5",
			"read 5: a note, by its parts")},
		// Go, by its declarations, the cursor on the one line 9 is in
		{"term.go:9", text(
			"outline term.go",
			"  title package term   term.go:1",
			"  type type *Term* struct   term.go:3",
			"    para Term is a view on the terminal.   term.go:3",
			"    func func (t *Term) *Draw*()   term.go:8 ◂",
			"  func func *New*() *Term   term.go:6",
			"read 5: Go, by its declarations")},
		// a type and its comment are at line 3: it is on the type
		{"term.go:3", text(
			"outline term.go",
			"  title package term   term.go:1",
			"  type type *Term* struct   term.go:3 ◂",
			"    para Term is a view on the terminal.   term.go:3",
			"    func func (t *Term) *Draw*()   term.go:8",
			"  func func *New*() *Term   term.go:6",
			"read 5: Go, by its declarations")},
		// Go half typed, as far as it reads
		{"new.go", text(
			"outline new.go",
			"  title package term   new.go:1",
			"  func func *New*() *Term   new.go:3",
			"read 2: Go, by its declarations: new.go:3"+
				": expected '}', found 'EOF'")},
		// Python, by its classes and defs, its docstring a note
		{"term.py", text(
			"outline term.py",
			"  title term: a view on the terminal.   term.py:1",
			"  para A program says what to show.   term.py:3",
			"  para A view draws it, and hands back what was"+
				" done.   term.py:5",
			"  para Kinds, never looks.   term.py:8",
			"  func def *draw*(tree)   term.py:12",
			"  type class *Term*   term.py:16",
			"    value *width* = 80   term.py:17",
			"    func def *key*()   term.py:19",
			"read 8: Python, by its classes and defs")},
		// a script is no note: its lines, by their indent
		{"show", text(
			"outline show",
			"  line #!/bin/sh   show:1",
			"  line exec ol -s   show:2",
			"read 2: a text, by its indent")},
	} {
		same(t, c.at, open(t, top, c.at, "read").tree(), c.want)
	}
}

// A folder is read whole, and again as a file in it is saved, or changes in
// ed.
func TestFolder(t *testing.T) {
	l := open(t, folder(t, "view", view), ".", "read")
	l.press("FOCUS")()
	walk(t, all(l.rows, l.cur), []step{
		{"its README's title, then its entries", nil, text(
			"view: a program and its view",
			"messages",
			"  plain data, a line each",
			"holds",
			"  program",
			"    the data and the cursor",
			"  view",
			"    how it shows",
			"cur: view")},
		{"a move in it leaves cur", l.on("02-holds/program"), text(
			"-   program",
			"+   program ◂")},
		{"a file saved is read again", l.sh(
			`echo "and the selection" >>02-holds/program`), text(
			"-     the data and the cursor",
			"+     the data and the cursor and the selection")},
		{"one unsaved is as ed holds it", l.hold("01-messages",
			text("plain data, a JSON line each")), text(
			"+ a folder, by its entries, as ed holds it unsaved",
			"-   plain data, a line each",
			"+   plain data, a JSON line each")},
		{"and so is another", l.hold("02-holds/view",
			text("how it is shown")), text(
			"-     how it shows",
			"+     how it is shown")},
		{"and as saved, once ed lets it go", func() {
			os.Remove(l.held("01-messages"))
		}, text(
			"-   plain data, a JSON line each",
			"+   plain data, a line each")},
		{"both", func() { os.Remove(l.held("02-holds/view")) }, text(
			"- a folder, by its entries, as ed holds it unsaved",
			"-     how it is shown",
			"+     how it shows")},
	})
}

// A folder is read again only where something in it is newer than the last
// read, and drawn again only where that says something else.
func TestNewer(t *testing.T) {
	top := folder(t, "view", view)
	sh(t, top, `touch -d "1 hour ago" $(find .)`)
	l := open(t, top, ".", "read")
	walk(t, l.drew, []step{
		// the stamp is put back before the file is closed, and heard
		{"a file changed under its old stamp is not read", l.sh(`{
			echo "keys  a rune"
			touch -d "1 hour ago" 01-messages
		} >>01-messages`), ""},
		{"one touched is", l.sh("touch 01-messages"), text(
			"  read 8",
			"+ read 10")},
		{"and draws nothing where it says the same", l.sh(
			"touch 01-messages"), ""},
		{"one made is read", l.sh(`echo "a rune" >03-keys`), text(
			"  read 10",
			"+ read 12")},
	})
}

// A folder leaves out what git ignores in it.
func TestIgnored(t *testing.T) {
	top := folder(t, "view", view)
	sh(t, top, `
		git init -q
		echo 02-holds >.gitignore`)
	same(t, "02-holds ignored", open(t, top, ".", "read").tree(), text(
		"outline view",
		"  title view: a program and its view   README:1",
		"  file messages   01-messages",
		"    para plain data, a line each   01-messages:1",
		"read 3: a folder, by its entries"))
}

// A folder's entries are read each by its kind; but a script, a program, a
// Python file, whose reader is a program and slow, and a link back up are
// names alone.
func TestEntries(t *testing.T) {
	top := folder(t, "term", term)
	sh(t, top, "ln -s . up")
	same(t, "term", open(t, top, ".", "read").tree(), text(
		"outline term",
		"  file show   show",
		"  file term   term",
		"  file term.go   term.go",
		"    para package term   term.go:1",
		"    type type *Term* struct   term.go:3",
		"      para Term is a view on the terminal.   term.go:3",
		"      func func (t *Term) *Draw*()   term.go:8",
		"    func func *New*() *Term   term.go:6",
		"  file term.py   term.py",
		"  folder up   up",
		"read 10: a folder, by its entries"))
}

// A folder is read level by level, till a megabyte of it is read, and what
// is left waits; and one with nothing in it says so. A text with nothing in it
// has no parts to count.
func TestMegabyte(t *testing.T) {
	half := strings.Repeat(NL, tree.Big/2)
	top := folder(t, "sys", map[string]string{
		"big/kinds":      half,
		"big/log":        half + half + half,
		"big/messages":   half,
		"deep/holds/one": half,
		"deep/holds/two": half,
		"deep/messages":  view["01-messages"]})
	sh(t, top, "mkdir empty; touch none")
	for _, c := range []struct{ at, want string }{
		// log, too big to be a note, costs nothing
		{"big", text(
			"outline big",
			"  file kinds   big/kinds",
			"  file log   big/log",
			"  waits messages   big/messages",
			"read 3: a folder, by its entries"+
				": over a megabyte, read to big/messages")},
		// messages, a level above one and two, is read before them
		{"deep", text(
			"outline deep",
			"  folder holds   deep/holds",
			"    file one   deep/holds/one",
			"    waits two   deep/holds/two",
			"  file messages   deep/messages",
			"    para plain data, a line each   deep/messages:1",
			"read 5: a folder, by its entries"+
				": over a megabyte, read to deep/holds/two")},
		{"empty", text(
			"empty",
			"  waits an empty folder   read#1",
			"read: a folder, by its entries")},
		{"none", text(
			"outline none",
			"read: a note, by its parts")},
	} {
		same(t, c.at, open(t, top, c.at, "read").tree(), c.want)
	}
}

// A file that is not read costs its path, so that a folder of many stops at
// a megabyte too.
func TestMany(t *testing.T) {
	top := folder(t, "sys", nil)
	name := func(i int) string {
		return fmt.Sprintf("%04d%s.py", i, strings.Repeat("n", 200))
	}
	over := tree.Big / len(top+"/"+name(0)) // the first past a megabyte
	for i := range over + 1 {
		os.WriteFile(top+"/"+name(i), nil, 0o644)
	}
	same(t, "many", open(t, top, ".", "read").says(), text(fmt.Sprintf(
		"read %d: a folder, by its entries: over a megabyte, read"+
			" to %s", over, name(over))))
}

// Marks and these are lists, a row a line, and a row that starts with a
// whole address is that place, once, less what a search says after it.
func TestList(t *testing.T) {
	top := folder(t, "sys", map[string]string{"note": note})
	l := open(t, top, "note", "read")
	at := l.state("marks")
	state.Put(at, []byte(text(top+"/note:3:Messages", top+"/note",
		top+"/note:3:Messages", "note:4", "https://example.org")))
	state.Write(l.state("cur/none"), at)
	ids := func() string {
		s := ""
		l.each(func(n *tree.Node, _ int) { s += n.ID + NL })
		return s
	}
	want := text(top+"/note:3", top+"/note", at+":3", at+":4", at+":5")
	settle(func() bool { return ids() == want })
	same(t, "marks", ids(), want)
	// printed, a row is the place it was, though note goes on to line 5
	out, _ := command(top, l.home, "-p", "read", at).Output()
	row, _, _ := strings.Cut(string(out), NL)
	same(t, "ol -p marks", row, "note:3: "+top+"/note:3:Messages")
}

// A desk's text is no note: each line is a row, by its indent, and so is that
// of the desk before, in gone.
func TestDeskText(t *testing.T) {
	l := &lens{t: t, dir: sys(t), home: t.TempDir()}
	for _, at := range []string{"desk/none", "gone/none/desk"} {
		at := l.state(at)
		state.Put(at, []byte(text("= work", "fm", "view  = edit",
			"  edit  ed")))
		out, _ := command(l.dir, l.home, "-p", "read", at).Output()
		same(t, at, strings.ReplaceAll(string(out), at, "desk"), text(
			"desk:1: = work",
			"desk:2: fm",
			"desk:3,4: view  = edit",
			"desk:4:   edit  ed"))
	}
}
