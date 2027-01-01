package test

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMarks: m keeps this, or what is named, and says it. marks is where, a
// noun as any file is, so the other words list, take out and clear.
func TestMarks(t *testing.T) {
	m := newMemory(t)
	scripts(t, m.bin, "X", "lens", "each", "nouns", "p", "r", "running",
		"take", "together", "unsaved", "written")
	for _, s := range []struct{ run, says, marks string }{
		{"r marks", "", ""},
		{"for i in $(seq 5); do m note:$i >/dev/null & done; wait; " +
			"wc -l <$(c -a marks); X marks >/dev/null",
			text("5"), ""},
		{"c note:3 && m", text("note", "note:3"), text("note:3")},
		{"m build", text("build"), text("build", "note:3")},
		{"c -a", text("build"), text("build", "note:3")},
		{"m note:5", text("note:5"), text("note:5", "build",
			"note:3")},
		{"m note:3", text("note:3"), text("note:3", "note:5",
			"build")},
		{"m nothing 2>&1 || true",
			text("m: it names nothing: nothing"),
			text("note:3", "note:5", "build")},
		{"cd /; r marks:2", text("note:5"),
			text("note:3", "note:5", "build")},
		{"r $(r marks:1)", text("Messages"),
			text("note:3", "note:5", "build")},
		{"X marks:2 >/dev/null", "", text("note:3", "build")},
		{"c -x note:5 m", text("note:5"), text("note:5", "note:3",
			"build")},
		{"X marks >/dev/null", "", ""},
		{"echo mine >marks; r marks; rm marks", text("mine"), ""},
	} {
		same(t, s.run, m.run(t, "bash", "-c", s.run)+"marks: "+
			m.run(t, "r", "marks"),
			s.says+"marks: "+s.marks)
	}
}

// TestDesk: desk is the text of the window's desk, a noun as any file is. It
// begins as the tree has it. What p puts there is moved in whole, and what was
// there is in gone, in the place of the desk that was there, beside the files;
// but a file empties gone. What is no desk p and X refuse, by its line, and
// nothing changes.
func TestDesk(t *testing.T) {
	m := newMemory(t)
	scripts(t, m.bin, "X", "nouns", "p", "r", "running", "take",
		"together", "unsaved", "written")
	begins := text("= _ | _", "fm", "view")
	plant(t, filepath.Dir(m.bin), map[string]string{"cmd/fr/desk": begins})
	lay, _ := filepath.Abs("../../../bin/lay")
	os.Symlink(lay, filepath.Join(m.bin, "lay"))
	at := filepath.Join(m.home, ".local/state/sys/desk/none")
	for _, s := range []struct {
		run, says, desk string
		moved           bool
	}{
		{"r desk", begins, begins, true},
		{"r desk:3", text("view"), begins, false},
		{"printf '= _ | shell\\nfm\\n' | p desk 2>&1 || true",
			text("p: desk:1: shell names nothing"), begins, false},
		{"p desk:1 '= view | view' 2>&1 || true", text(
			"p: desk:1: view stands there twice"), begins,
			false},
		{"echo '= _' | p desk 2>&1; X desk:2,3 2>&1 || true", text(
			"p: nothing to lay", "X: nothing to lay"), begins,
			false},
		{"echo shell | p desk:3 >/dev/null", "",
			text("= _ | _", "fm", "shell"), true},
		{"X desk:2 >/dev/null", "", text("= _ | _", "shell"), true},
		{"r gone/desk | p desk >/dev/null", "",
			text("= _ | _", "fm", "shell"), true},
		{"echo fig >desk; X note ./desk; X desk:2; p desk:2 view; " +
			"r gone/desk; ls $(c -a gone)", text("gone/note",
			"gone/desk.2", "gone/desk:2", "desk:2", "= _ | _",
			"shell", "desk", "desk.2", "note"),
			text("= _ | _", "view"), true},
		{"X build; ls $(c -a gone)", text("gone/build", "build"),
			text("= _ | _", "view"), false},
	} {
		was, _ := os.Open(at) // held, or a new one may get its number
		same(t, s.run, m.run(t, "bash", "-c", s.run), s.says)
		same(t, s.run+", and the desk is", m.run(t, "cat", at), s.desk)
		before, _ := was.Stat()
		after, _ := os.Stat(at)
		if moved := !os.SameFile(before, after); moved != s.moved {
			t.Errorf("%s: moved into place: %v", s.run, moved)
		}
	}
}

// TestWalk: ] makes this the next of these and [ the one before, from a line
// between two of them, or from a thing that is none; what is gone is passed
// over, and an end says so and moves nothing.
func TestWalk(t *testing.T) {
	m := newMemory(t)
	scripts(t, m.bin, "c", "walk")
	plant(t, m.work, map[string]string{"my note": text("Messages")})
	const last, first = "c: that was the last of these",
		"c: that was the first of these"
	at := func(name string) string { return m.work + "/" + name }
	these := map[string]string{"these/none": text(at("build"), at("gone"),
		at("my note"), at("note:2:Messages: draw, ask"),
		at("note:4"), at("note:4"), at("note:5"))}
	same(t, "none", m.run(t, "bash", "-c", "c ] 2>&1 || true"),
		text("c: these is empty"))
	plant(t, filepath.Join(m.home, ".local/state/sys"), these)
	for _, s := range []struct{ from, way, says string }{
		{"build", "]", text("my note")},
		{"my note", "]", text("note:2")},
		{"note:2", "]", text("note:4")},
		{"note:4", "]", text("note:5")},
		{"note:5", "]", text(last, "note:5")},
		{"note:5", "[", text("note:4")},
		{"note:4", "[", text("note:2")},
		{"my note", "[", text("build")},
		{"build", "[", text(first, "build")},
		{"note:3", "]", text("note:4")},
		{"note:3", "[", text("note:2")},
		{"note:1", "]", text("note:2")},
		{"note:1", "[", text("my note")},
		{".", "]", text("build")},
		{".", "[", text("note:5")},
	} {
		run := "c '" + s.from + "' >/dev/null; c " + s.way +
			" 2>&1 >/dev/null; c -a"
		same(t, s.from+" "+s.way, m.run(t, "bash", "-c", run), s.says)
	}
}

// TestWalkAny: a url and a commit are rows of these like any other.
func TestWalkAny(t *testing.T) {
	m := kinds(t)
	scripts(t, m.bin, "walk")
	head := m.work + ":" + m.said(t, "git", "rev-parse", "HEAD")
	rows := []string{"https://example.org", head}
	plant(t, filepath.Join(m.home, ".local/state/sys"),
		map[string]string{"these/none": text(rows...)})
	for _, row := range rows {
		m.run(t, "c", "]")
		same(t, "c ]", m.said(t, "c", "-a"), row)
	}
}
