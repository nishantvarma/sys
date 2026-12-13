// Package test drives ed as a host does, through its stream (ed -s): keys,
// clicks and drags go in as JSON lines, and what ed shows comes back, so a
// check reads the lines and the mode a person would see. What ed draws
// itself is checked on a terminal (onTerm).
package test

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"sys/lib/outline"
	"sys/lib/vt"
)

// ragged is the first paragraph of the canonical note, its lines run short
// and long (`lib/outline/testdata/ragged`), and filled is what = makes of it
// (`lib/outline/testdata/filled`). Each test edits ragged, or the least of it.
var (
	ragged = []string{"Its lines ran short",
		"for they were wrapped by hand, and an edit has left them" +
			" uneven, long or short;",
		"reflow fills the paragraph again, first fit, to the measure."}
	filled = []string{
		"Its lines ran short for they were wrapped by hand, and an" +
			" edit has left",
		"them uneven, long or short; reflow fills the paragraph" +
			" again, first fit,",
		"to the measure."}
)

// built is ed made from this tree, as ./build makes it, once for all the
// tests.
var built string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ed")
	if err == nil {
		built, err = build(dir, "ed")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	m.Run()
	os.RemoveAll(dir)
}

// build tangles a program of this tree and compiles it into dir, as
// ./build does.
func build(dir, name string) (string, error) {
	tangle, bin := filepath.Join(dir, "tangle"), filepath.Join(dir, name)
	for _, c := range [][]string{
		{"../../tangle", "go", "build", "-o", tangle, "main.go"},
		{"..", tangle},
		{"..", "go", "build", "-o", bin, "main.go"},
	} {
		cmd := exec.Command(c[1], c[2:]...)
		cmd.Dir = c[0]
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("%s: %v\n%s",
				strings.Join(c[1:], " "), err, out)
		}
	}
	return bin, nil
}

// shown is what ed drew last: the kind of tree, a text or its keys; its
// lines; the text selected, a break as \n; and its foot, ed's message and
// then its state, the mode and + while unsaved.
type shown struct {
	kind  string
	lines []string
	sel   string
	foot  string
}

type press func(...outline.Key) shown

// ed starts ed -s on a new file holding lines, with env last in its
// environment, and returns the file and a way to press keys in it (on).
func ed(t *testing.T, lines []string, env ...string) (string, press) {
	file := filepath.Join(t.TempDir(), "note")
	os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	p, _ := on(t, file, env...)
	return file, p
}

// on starts ed -s on the file as it is, outside a frame unless env names
// one, and returns a way to press keys in it and its process. A key names
// a line from 1, as :1. With no file it starts ed -s -f, on what cur
// names.
func on(t *testing.T, file string, env ...string) (press, *exec.Cmd) {
	args := []string{"-s", file}
	if file == "" {
		args = []string{"-s", "-f"}
	}
	c := exec.Command(built, args...)
	c.Env = append(os.Environ(), "HOME="+t.TempDir(), "TMUX_PANE=",
		"STUDIO=")
	c.Env = append(c.Env, env...)
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); c.Wait() })
	dec := json.NewDecoder(bufio.NewReader(out))
	enc := json.NewEncoder(in)
	id := "" // the file, as ed names it
	next := func() shown {
		// a message that draws nothing, such as a copy's, comes before
		// the draw
		var m struct {
			Draw *struct {
				Tree   outline.Node
				Status string
				State  []string
			}
		}
		for m.Draw == nil {
			if err := dec.Decode(&m); err != nil {
				t.Fatal(err)
			}
		}
		id = m.Draw.Tree.ID
		s := shown{kind: m.Draw.Tree.Kind}
		for _, l := range m.Draw.Tree.Kids {
			s.lines = append(s.lines, l.Text)
			for _, r := range l.Runs {
				if r.Sel {
					s.sel += r.Text
				}
			}
		}
		s.foot = strings.TrimSpace(m.Draw.Status + "  " +
			strings.Join(m.Draw.State, " "))
		return s
	}
	next()
	return func(ks ...outline.Key) shown {
		var s shown
		for _, k := range ks {
			if k.Node != "" {
				k.Node = id + k.Node
			}
			enc.Encode(map[string]outline.Key{"key": k})
			s = next()
		}
		return s
	}, c
}

func keys(names ...string) []outline.Key {
	var ks []outline.Key
	for _, n := range names {
		ks = append(ks, outline.Key{Name: n})
	}
	return ks
}

// at is the key name on rune r of line, such as :1; with no name it is a
// click.
func at(name, line string, r int) []outline.Key {
	return []outline.Key{{Name: name, Node: line, At: r}}
}

// step is keys to press and what ed shows after them.
type step struct {
	keys      []outline.Key
	lines     []string
	sel, foot string
}

// walk presses each step's keys in turn, and reports where what ed shows
// is not the step's.
func walk(t *testing.T, press press, steps []step) {
	t.Helper()
	for _, s := range steps {
		got := press(s.keys...)
		want := shown{"text", s.lines, s.sel, s.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%v: %q, want %q", s.keys, got, want)
		}
	}
}

func read(p string) string {
	b, _ := os.ReadFile(p)
	return string(b)
}

func settled(ok func() bool) bool {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		if ok() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ok()
}

// A drag selects to the line's last rune, in normal, where c and . take it.
func TestDrag(t *testing.T) {
	_, press := ed(t, ragged[:2])
	cut := []string{"Its lines ", ragged[1]}
	x := []string{"Its lines X", ragged[1]}
	xx := []string{x[0], "X" + ragged[1][3:]}
	walk(t, press, []step{
		{at("", ":1", 11), ragged[:2], "", "normal"},
		{at("DRAG", ":1", 30), ragged[:2], "ran short", "normal"},
		{keys("c"), cut, "", "insert +"},
		{keys("X"), x, "", "insert +"},
		{keys("ESC"), x, "", "normal +"},
		{at("", ":2", 1), x, "", "normal +"},
		{at("DRAG", ":2", 3), x, "for", "normal +"},
		{keys("."), xx, "", "normal +"},
	})
}

// The first undo after a drag undoes the edit before it, as after an empty i.
func TestUndoAfterDrag(t *testing.T) {
	_, press := ed(t, ragged[:1])
	d := []string{"ts lines ran short"}
	walk(t, press, []step{
		{keys("d"), d, "", "normal +"},
		{at("", ":1", 1), d, "", "normal +"},
		{at("DRAG", ":1", 2), d, "ts", "normal +"},
		{keys("C-z"), ragged[:1], "", "normal +"},
		{keys("i"), ragged[:1], "", "insert +"},
		{keys("ESC"), ragged[:1], "", "normal +"},
		{keys("u"), ragged[:1], "", "nothing to undo  normal +"},
	})
}

// In insert, ctrl-z and ctrl-y step one change at a time, and what is
// typed after a redo is a change of its own.
func TestUndoInInsert(t *testing.T) {
	_, press := ed(t, ragged[:1])
	x := []string{"X" + ragged[0]}
	walk(t, press, []step{
		{keys("i"), ragged[:1], "", "insert"},
		{keys("X"), x, "", "insert +"},
		{keys("C-z"), ragged[:1], "", "insert +"},
		{keys("C-y"), x, "", "insert +"},
		{keys("Y"), []string{"XY" + ragged[0]}, "", "insert +"},
		{keys("C-z"), x, "", "insert +"},
	})
}

// . does not type again an insert with a drag in it, since the mouse's
// part of it is no key.
func TestRepeatSkipsDrag(t *testing.T) {
	_, press := ed(t, ragged)
	x := []string{"X" + ragged[0], ragged[1], ragged[2]}
	xx := []string{x[0], "X" + ragged[1][3:], ragged[2]}
	walk(t, press, []step{
		{keys("i"), ragged, "", "insert"},
		{keys("X"), x, "", "insert +"},
		{at("", ":2", 1), x, "", "insert +"},
		{at("DRAG", ":2", 3), x, "for", "insert +"},
		{keys("X"), xx, "", "insert +"},
		{keys("ESC"), xx, "", "normal +"},
		{at("", ":3", 1), xx, "", "normal +"},
		{keys("."), xx, "", "nothing to repeat  normal +"},
	})
}

// Shift grows the selection by the motion, with its ends where the mode's
// caret sits: on runes in normal, and between them in insert, where one
// shift holds one rune. Esc and an undo keep the runes it held.
func TestShift(t *testing.T) {
	_, press := ed(t, ragged[:2])
	x := []string{"X", ragged[1]}
	walk(t, press, []step{
		{keys("S-RIGHT"), ragged[:2], "It", "normal"},
		{keys("i"), ragged[:2], "", "insert"},
		{keys("S-RIGHT"), ragged[:2], "I", "insert"},
		{keys("C-S-RIGHT"), ragged[:2], "Its ", "insert"},
		{keys("S-END"), ragged[:2], ragged[0], "insert"},
		{keys("X"), x, "", "insert +"},
		{keys("S-DOWN"), x, "\nf", "insert +"},
		{keys("ESC"), x, "\nf", "normal +"},
		{keys("u"), ragged[:2], ragged[0], "normal +"},
	})
}

// y copies the selection and lets it go, so p puts the line below it. Esc
// in normal lets a selection go, as space does. ctrl-c copies it and keeps
// it, as a plain editor's copy does.
func TestYank(t *testing.T) {
	_, press := ed(t, ragged[:2])
	put := []string{ragged[0], ragged[0], ragged[1]}
	walk(t, press, []step{
		{keys("x"), ragged[:2], ragged[0] + "\n", "normal"},
		{keys("y"), ragged[:2], "", "normal"},
		{keys("p"), put, "", "normal +"},
		{keys("x"), put, ragged[0] + "\n", "normal +"},
		{keys("C-c"), put, ragged[0] + "\n", "normal +"},
		{keys("ESC"), put, "", "normal +"},
	})
}

// Y copies from the cursor to the line's end, and the cursor stays.
func TestYankToEnd(t *testing.T) {
	for _, s := range []step{
		{keys("Y", "P"), []string{ragged[0] + ragged[0]}, "",
			"normal +"},
		{keys("w", "Y", "P"),
			[]string{"Its lines ran short lines ran short"}, "",
			"normal +"},
	} {
		_, press := ed(t, ragged[:1])
		walk(t, press, []step{s})
	}
}

// ; finds the last f t F T again in its own direction, and , in the other.
func TestFindAgain(t *testing.T) {
	_, press := ed(t, ragged[:1])
	walk(t, press, []step{
		{keys("f", "s"), ragged[:1], "Its", "normal"},
		{keys(";"), ragged[:1], "s lines", "normal"},
		{keys("$", ","), ragged[:1], "short", "normal"},
		{keys("0", "t", "s"), ragged[:1], "It", "normal"},
		{keys(";"), ragged[:1], "ts line", "normal"},
	})
}

// ' trades the selection for the one left by a jump or let go.
func TestBack(t *testing.T) {
	_, press := ed(t, ragged)
	line := ragged[0] + "\n"
	walk(t, press, []step{
		{keys("x", "y"), ragged, "", "normal"},
		{keys("'"), ragged, line, "normal"},
		{keys("G"), ragged, "", "normal"},
		{keys("'"), ragged, line, "normal"},
	})
}

// m selects to the bracket that pairs with the one under the cursor, and
// on a bracket that none pairs with the cursor stays where it is.
func TestMatch(t *testing.T) {
	for _, s := range []step{
		{keys("m"), []string{"(Its lines) ran short"}, "(Its lines)",
			"normal"},
		{keys("m"), []string{"(Its lines ran short"}, "", "normal"},
	} {
		_, press := ed(t, s.lines)
		walk(t, press, []step{s})
	}
}

// ~ flips the selection's case and keeps it selected.
func TestFlipCase(t *testing.T) {
	_, press := ed(t, ragged[:1])
	flipped := "iTS LINES RAN SHORT"
	walk(t, press, []step{
		{keys("x", "~"), []string{flipped}, flipped + "\n",
			"normal +"},
		{keys("."), ragged[:1], ragged[0] + "\n", "normal +"},
	})
}

// In extend, o trades the selection's ends.
func TestSwapEnds(t *testing.T) {
	for _, s := range []step{
		{keys("w", "w", "v", "h"), ragged[:1], " lines", "extend"},
		{keys("w", "w", "v", "o", "h"), ragged[:1], "s lines ",
			"extend"},
	} {
		_, press := ed(t, ragged[:1])
		walk(t, press, []step{s})
	}
}

// In insert, a plain editor's keys move, select and delete as they do
// there: an arrow puts the caret at a selection's end on its side, ctrl
// and an arrow move a word, and delete takes what is after the caret, a
// line's break joining the next line on.
func TestPlainKeys(t *testing.T) {
	_, press := ed(t, ragged[:2])
	l := []string{"Its ines ran short", ragged[1]}
	joined := []string{l[0] + ragged[1]}
	walk(t, press, []step{
		{keys("i"), ragged[:2], "", "insert"},
		{keys("C-RIGHT"), ragged[:2], "", "insert"},
		{keys("S-END"), ragged[:2], "lines ran short", "insert"},
		{keys("LEFT"), ragged[:2], "", "insert"},
		{keys("DELETE"), l, "", "insert +"},
		{keys("END"), l, "", "insert +"},
		{keys("DELETE"), joined, "", "insert +"},
		{keys("C-a"), joined, joined[0], "insert +"},
		{keys("DELETE"), []string{""}, "", "insert +"},
	})
}

// In insert, ctrl with an arrow, backspace or delete goes a word along the
// line, and from its start or end across its break.
func TestWords(t *testing.T) {
	_, press := ed(t, ragged[:2])
	cut := []string{"lines ran short", ragged[1]}
	short := []string{"lines ran ", ragged[1]}
	joined := []string{short[0] + ragged[1]}
	walk(t, press, []step{
		{keys("i"), ragged[:2], "", "insert"},
		{keys("C-DELETE"), cut, "", "insert +"},
		{keys("END"), cut, "", "insert +"},
		{keys("C-BACKSPACE"), short, "", "insert +"},
		{keys("C-RIGHT"), short, "", "insert +"},
		{keys("C-BACKSPACE"), joined, "", "insert +"},
		{keys("C-S-LEFT"), joined, "ran ", "insert +"},
	})
}

// A middle click pastes where it falls, past a line's end too, in either mode.
func TestPasteWhereItFalls(t *testing.T) {
	paste := outline.Key{Name: "PASTE", Node: ":1", At: 30,
		Text: " by hand"}
	pasted := []string{ragged[0] + " by hand"}
	for _, s := range []step{
		{[]outline.Key{paste}, pasted, "", "normal +"},
		{append(keys("i"), paste), pasted, "", "insert +"},
	} {
		_, press := ed(t, ragged[:1])
		walk(t, press, []step{s})
	}
}

// = refills the paragraph the caret is in and leaves its lines selected.
func TestReflow(t *testing.T) {
	_, press := ed(t, ragged)
	all := strings.Join(filled, "\n") + "\n"
	walk(t, press, []step{
		{keys("j", "="), filled, all, "normal +"},
		{keys("="), filled, all, "filled already  normal +"},
		{keys("u"), ragged, "", "normal +"},
	})
}

// In a program, = refills the text of a comment, after its mark, and never
// code.
func TestReflowComment(t *testing.T) {
	// the least of `lib/outline/testdata/program`
	program := []string{"package p", "",
		"// Reflow refills a paragraph, its lines", "// run short,",
		"// and keeps the lines its parts start on.",
		"func Reflow() {}"}
	refilled := []string{"package p", "",
		"// Reflow refills a paragraph, its lines run short, and" +
			" keeps the lines its",
		"// parts start on.", "func Reflow() {}"}
	file := filepath.Join(t.TempDir(), "p.go")
	os.WriteFile(file, []byte(strings.Join(program, "\n")+"\n"), 0o644)
	press, _ := on(t, file)
	comment := strings.Join(refilled[2:4], "\n") + "\n"
	walk(t, press, []step{
		{keys("="), program, "", "nothing here to refill  normal"},
		{keys("j", "j", "="), refilled, comment, "normal +"},
	})
}

// ed -f follows cur as fm's cursor moves: onto a file it edits, and onto a
// folder with no README it lets the file go for an empty buffer, rather
// than show the one the cursor left. Any key, here a size, has it look at
// cur.
func TestChase(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, "note")
	os.WriteFile(file, []byte(ragged[0]+"\n"), 0o644)
	cur := filepath.Join(home, ".local/state/sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	os.WriteFile(cur, []byte(file+"\n"), 0o644)
	press, _ := on(t, "", "HOME="+home)
	for _, c := range []struct {
		cur   string
		lines []string
		foot  string
	}{
		{dir, []string{""}, "cur names nothing ed edits  normal"},
		{file, ragged[:1], "normal"},
	} {
		os.WriteFile(cur, []byte(c.cur+"\n"), 0o644)
		got := press(keys("RESIZE")...)
		want := shown{"text", c.lines, "", c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.cur, got, want)
		}
	}
}

// In a frame ed marks its work unsaved from an edit until a save or its end.
func TestFrame(t *testing.T) {
	home := t.TempDir()
	sys := filepath.Join(home, ".local/state/sys")
	mark := filepath.Join(sys, "unsaved", "none")
	text := filepath.Join(sys, "text", "none")
	for _, p := range []string{mark, text} {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("/left/by/a/killed/ed\n"), 0o644)
	}
	t.Run("slot", func(t *testing.T) {
		file, press := ed(t, ragged[:1], "HOME="+home, "STUDIO=ed")
		named := file + "\n"
		for _, c := range []struct{ key, foot, mark, text string }{
			{"d", "normal +", named, "ts lines ran short\n"},
			{"d", "normal +", named, "s lines ran short\n"},
			{"s", "wrote " + file + "  normal", "", ""},
			{"d", "normal +", named, " lines ran short\n"},
		} {
			foot := press(keys(c.key)...).foot
			if foot != c.foot || read(mark) != c.mark ||
				read(text) != c.text {
				t.Errorf("%s: %q %q %q, want %q %q %q", c.key,
					foot, read(mark), read(text),
					c.foot, c.mark, c.text)
			}
		}
	})
	if read(mark)+read(text) != "" {
		t.Errorf("ed ended: %q %q, want none", read(mark), read(text))
	}
}

// A save renames a new file over a link's target, but rewrites a hard link's.
func TestSave(t *testing.T) {
	perm := fs.FileMode(0o750)
	for _, c := range []struct {
		link    func(oldname, newname string) error
		inPlace bool
		holds   string // the folder, as ls -AF lists it
	}{
		{os.Symlink, false, "note other@"},
		{os.Link, true, "note other"},
	} {
		dir := t.TempDir()
		note := filepath.Join(dir, "note")
		other := filepath.Join(dir, "other")
		os.WriteFile(note, []byte(ragged[0]+"\n"), perm)
		c.link(note, other)
		was, _ := os.Stat(note)
		press, _ := on(t, other)
		press(keys("i", "X", "ESC", "s")...)
		now, _ := os.Stat(note)
		ents, _ := os.ReadDir(dir)
		var names []string
		for _, e := range ents {
			if e.Type()&fs.ModeSymlink != 0 {
				names = append(names, e.Name()+"@")
			} else {
				names = append(names, e.Name())
			}
		}
		holds, want := strings.Join(names, " "), "X"+ragged[0]+"\n"
		inPlace, mode := os.SameFile(was, now), now.Mode().Perm()
		if inPlace != c.inPlace || holds != c.holds || mode != perm ||
			read(note) != want || read(other) != want {
			t.Errorf("%t %q %v %q %q, want %t %q %v %q", inPlace,
				holds, mode, read(note), read(other),
				c.inPlace, c.holds, perm, want)
		}
	}
}

// A left click and a save move cur to their line only while cur is ed's file:
// a file a program hands ed, as git does its commit message, leaves cur where
// it was. ed -f, which follows cur, says a click alone.
func TestSayCur(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, "note")
	os.WriteFile(file, []byte(strings.Join(ragged, "\n")+"\n"), 0o644)
	cur := filepath.Join(home, ".local/state/sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	click, save := at("", ":2", 0), keys("j", "s")
	for _, c := range []struct {
		name, file string // no file is ed -f
		do         []outline.Key
		was, want  string
	}{
		{"click", file, click, file, file + ":2"},
		{"click", file, click, dir, dir},
		{"save", file, save, file, file + ":2"},
		{"save", file, save, dir, dir},
		{"click, -f", "", click, file, file + ":2"},
		{"save, -f", "", save, file, file},
	} {
		os.WriteFile(cur, []byte(c.was+"\n"), 0o644)
		press, _ := on(t, c.file, "HOME="+home)
		press(c.do...)
		if got := strings.TrimSpace(read(cur)); got != c.want {
			t.Errorf("%s, cur %s: %q, want %q", c.name, c.was, got,
				c.want)
		}
	}
}

// The end of a drag makes what it selected X's primary selection, and the end
// of one that selected nothing leaves it.
func TestPrimary(t *testing.T) {
	bin := t.TempDir()
	primary := filepath.Join(bin, "primary")
	os.WriteFile(filepath.Join(bin, "xclip"),
		[]byte("#!/bin/sh\n{ echo \"$*\"; cat; } >"+primary+"\n"),
		0o755)
	_, press := ed(t, ragged[:1], "DISPLAY=:none",
		"PATH="+bin+":"+os.Getenv("PATH"))
	for _, c := range []struct {
		what string
		do   []outline.Key
		want string
	}{
		{"a click", append(at("", ":1", 5), keys("MOUSEUP")...), ""},
		{"a drag over lines", append(at("DRAG", ":1", 9),
			keys("MOUSEUP")...), "-selection primary\nlines"},
	} {
		press(c.do...)
		if got := read(primary); got != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
}

// In a frame, Tab runs l last and q l fm, telling it the slot, and type
// nothing; q asks first of work unsaved, which stays. Outside a frame, ed says
// there are no tabs.
func TestTab(t *testing.T) {
	bin, ran := t.TempDir(), filepath.Join(t.TempDir(), "ran")
	os.WriteFile(filepath.Join(bin, "l"),
		[]byte("#!/bin/sh\necho \"$STUDIO $*\" >"+ran+"\n"), 0o755)
	path := "PATH=" + bin + ":" + os.Getenv("PATH")
	const cut = "ts lines ran short"
	for _, c := range []struct{ slot, keys, line, foot, told string }{
		{"view", "TAB", ragged[0], "normal", "view last\n"},
		{"", "TAB", ragged[0], "no tabs outside a frame  normal", ""},
		{"view", "q", ragged[0], "normal", "view fm\n"},
		{"view", "d q", cut, "unsaved — s saves, q again leaves it" +
			" unsaved  normal +", ""},
		{"view", "d q q", cut, "normal +", "view fm\n"},
	} {
		os.Remove(ran)
		_, press := ed(t, ragged[:1], path, "STUDIO="+c.slot)
		got := press(keys(strings.Fields(c.keys)...)...)
		want := shown{"text", []string{c.line}, "", c.foot}
		settled(func() bool { return read(ran) == c.told })
		if !reflect.DeepEqual(got, want) || read(ran) != c.told {
			t.Errorf("%q %s: %q, l told %q; want %q, %q", c.slot,
				c.keys, got, read(ran), want, c.told)
		}
	}
}

// A hang-up, as the frame's end gives ed's pane, takes its marks with it.
func TestHangup(t *testing.T) {
	home, file := t.TempDir(), filepath.Join(t.TempDir(), "note")
	os.WriteFile(file, []byte(ragged[0]+"\n"), 0o644)
	press, c := on(t, file, "HOME="+home, "STUDIO=view")
	press(keys("d")...)
	sys := filepath.Join(home, ".local/state/sys")
	mark := filepath.Join(sys, "unsaved", "none")
	text := filepath.Join(sys, "text", "none")
	named, held := file+"\n", "ts lines ran short\n"
	if !settled(func() bool {
		return read(mark) == named && read(text) == held
	}) {
		t.Fatalf("an edit: %q %q, want %q %q", read(mark), read(text),
			named, held)
	}
	c.Process.Signal(syscall.SIGHUP)
	c.Wait()
	for _, p := range []string{mark, text} {
		if _, err := os.Stat(p); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("hung up, %s stays: %v", p, err)
		}
	}
}

// act is a named thing done at st's terminal, and the screen's first lines
// once ed has drawn what it does.
type act struct {
	what string
	do   func(*vt.Term)
	want []string
}

// onTerm runs ed on a file holding lines, on st's terminal as vt keeps it,
// and does each act there in turn: st sends ed what a person types or
// presses, and the check reads as many lines of the screen as the file
// has.
func onTerm(t *testing.T, lines []string, acts []act) {
	file := filepath.Join(t.TempDir(), "note")
	os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	c := exec.Command(built, file)
	c.Env = append(os.Environ(), "HOME="+t.TempDir(), "TMUX_PANE=",
		"STUDIO=")
	pty, err := vt.Start(c, 100, 8)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Process.Kill(); pty.Close(); c.Wait() })
	var mu sync.Mutex
	screen := vt.New(100, 8, pty)
	go func() {
		for b := make([]byte, 4096); ; {
			n, err := pty.Read(b)
			mu.Lock()
			screen.Write(b[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	shown := func() []string {
		mu.Lock()
		defer mu.Unlock()
		var rows []string
		for y := range lines {
			var s strings.Builder
			for _, c := range screen.Line(y) {
				// a wide rune's second cell holds no rune
				if c.Attr&vt.Wdummy == 0 {
					s.WriteRune(c.Rune)
				}
			}
			rows = append(rows, strings.TrimRight(s.String(), " "))
		}
		return rows
	}
	for _, a := range acts {
		mu.Lock()
		a.do(screen)
		mu.Unlock()
		if !settled(func() bool {
			return reflect.DeepEqual(shown(), a.want)
		}) {
			t.Errorf("%s: %q, want %q", a.what, shown(), a.want)
		}
	}
}

// A wide rune takes two columns: at the end of a line of 😀 wider than
// the terminal, ed scrolls so the end shows, its columns counted as st
// counts them.
func TestTermWide(t *testing.T) {
	wide := strings.Repeat("😀", 60) + "end"
	onTerm(t, []string{wide}, []act{
		{"end", key(vt.End, 0),
			[]string{" " + strings.Repeat("😀", 48) + "end"}},
	})
}

func types(text string) func(*vt.Term) {
	return func(st *vt.Term) {
		for _, r := range text {
			st.Type(r, 0)
		}
	}
}

func key(k vt.Key, m vt.Mod) func(*vt.Term) {
	return func(st *vt.Term) { st.Key(k, m) }
}

// On st's terminal ed has keys sent as xterm sends them, so home, end and
// delete reach it by their names, shift with them: shift and end selects
// to the line's end, which X types over, and after home, delete takes the
// X. Ctrl and backspace sends the byte that plain backspace does not, and
// takes a word.
func TestTermKeys(t *testing.T) {
	onTerm(t, ragged[:1], []act{
		{"drawn", types(""), []string{" " + ragged[0]}},
		{"i", types("i"), []string{" " + ragged[0]}},
		{"shift and end", key(vt.End, vt.Shift),
			[]string{" " + ragged[0]}},
		{"X", types("X"), []string{" X"}},
		{"home", key(vt.Home, 0), []string{" X"}},
		{"delete", key(vt.Delete, 0), []string{""}},
		{"its lines", types("its lines"), []string{" its lines"}},
		{"ctrl and backspace", key(vt.Backspace, vt.Ctrl),
			[]string{" its"}},
	})
}
