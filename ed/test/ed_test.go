// Package test drives ed as a host does, through its stream (ed -s): keys,
// clicks and drags go in as JSON lines and what it shows comes back, so a
// check reads the lines and the mode a person would see. What ed draws
// itself, its check runs ed on a terminal.
package test

import (
	"bufio"
	"encoding/json"
	"errors"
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

	"sys/outline"
	"sys/vt"
)

// ragged is the first paragraph of the canonical note, its lines run short
// and long (`outline/testdata/ragged`), and filled is what = makes of it
// (`outline/testdata/filled`): each test edits it, or the least of it.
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

// built is ed made from this tree, as ./build makes it: tangled, then
// compiled, into a folder of the test's own.
func built(t *testing.T) string {
	dir := t.TempDir()
	tangle := filepath.Join(dir, "tangle")
	run := func(in string, args ...string) {
		c := exec.Command(args[0], args[1:]...)
		c.Dir = in
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err,
				out)
		}
	}
	run("../../tangle", "go", "build", "-o", tangle, "main.go")
	run("..", tangle)
	run("..", "go", "build", "-o", filepath.Join(dir, "ed"), "main.go")
	return filepath.Join(dir, "ed")
}

// shown is what ed drew last: the kind of tree, a text or its keys; its
// lines; the text selected, a break as \n; and its foot, the bottom line,
// its word and then its state, the mode and + while unsaved.
type shown struct {
	kind  string
	lines []string
	sel   string
	foot  string
}

// ed is ed -s on a file holding lines, env the last of its environment,
// and a way to send it a key (on).
func ed(t *testing.T, lines []string, env ...string) (string,
	func(outline.Key) shown) {
	file := filepath.Join(t.TempDir(), "note")
	os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	return file, on(t, file, env...)
}

// on is ed -s on the file as it is, outside a frame unless env says one,
// and a way to send it a key, which answers with what ed shows next. A
// key on a line names it from 1, as :1. With no file it is ed -s -f, on
// what cur names.
func on(t *testing.T, file string, env ...string) func(outline.Key) shown {
	args := []string{"-s", file}
	if file == "" {
		args = []string{"-s", "-f"}
	}
	c := exec.Command(built(t), args...)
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
	next := func() shown {
		// a message that draws nothing, a copy's, goes before the draw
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
	return func(k outline.Key) shown {
		if k.Node != "" {
			k.Node = file + k.Node
		}
		enc.Encode(map[string]outline.Key{"key": k})
		return next()
	}
}

// keys presses each of ks in turn, a letter or a name as tty spells it,
// and answers with what ed shows after the last.
func keys(press func(outline.Key) shown, ks ...string) shown {
	var s shown
	for _, k := range ks {
		s = press(outline.Key{Name: k})
	}
	return s
}

// read is the text of the file at p, empty when there is none.
func read(p string) string {
	b, _ := os.ReadFile(p)
	return string(b)
}

// settled is whether ok comes to hold within a few seconds.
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
	for _, c := range []struct {
		key, line string
		at        int
		lines     []string
		sel, foot string
	}{
		{"", ":1", 11, ragged[:2], "", "normal"},
		{"DRAG", ":1", 30, ragged[:2], "ran short", "normal"},
		{"c", "", 0, cut, "", "insert +"},
		{"X", "", 0, x, "", "insert +"},
		{"ESC", "", 0, x, "", "normal +"},
		{"", ":2", 1, x, "", "normal +"},
		{"DRAG", ":2", 3, x, "for", "normal +"},
		{".", "", 0, xx, "", "normal +"},
	} {
		got := press(outline.Key{Name: c.key, Node: c.line, At: c.at})
		want := shown{"text", c.lines, c.sel, c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s %s %d: %q, want %q", c.key, c.line, c.at,
				got, want)
		}
	}
}

// The first undo after a drag undoes the edit before it, as after an empty i.
func TestUndoAfterDrag(t *testing.T) {
	_, press := ed(t, ragged[:1])
	d := []string{"ts lines ran short"}
	for _, c := range []struct {
		key, line string
		at        int
		lines     []string
		sel, foot string
	}{
		{"d", "", 0, d, "", "normal +"},
		{"", ":1", 1, d, "", "normal +"},
		{"DRAG", ":1", 2, d, "ts", "normal +"},
		{"C-z", "", 0, ragged[:1], "", "normal +"},
		{"i", "", 0, ragged[:1], "", "insert +"},
		{"ESC", "", 0, ragged[:1], "", "normal +"},
		{"u", "", 0, ragged[:1], "", "nothing to undo  normal +"},
	} {
		got := press(outline.Key{Name: c.key, Node: c.line, At: c.at})
		want := shown{"text", c.lines, c.sel, c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s %s %d: %q, want %q", c.key, c.line, c.at,
				got, want)
		}
	}
}

// In insert, ctrl-z and ctrl-y step a change at a time, a redo's own too.
func TestUndoInInsert(t *testing.T) {
	_, press := ed(t, ragged[:1])
	x := []string{"X" + ragged[0]}
	for _, c := range []struct {
		key   string
		lines []string
		foot  string
	}{
		{"i", ragged[:1], "insert"},
		{"X", x, "insert +"},
		{"C-z", ragged[:1], "insert +"},
		{"C-y", x, "insert +"},
		{"Y", []string{"XY" + ragged[0]}, "insert +"},
		{"C-z", x, "insert +"},
	} {
		got := press(outline.Key{Name: c.key})
		want := shown{"text", c.lines, "", c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.key, got, want)
		}
	}
}

// . types no insert a drag was part of: the mouse's part of it is no key.
func TestRepeatSkipsDrag(t *testing.T) {
	_, press := ed(t, ragged)
	x := []string{"X" + ragged[0], ragged[1], ragged[2]}
	xx := []string{x[0], "X" + ragged[1][3:], ragged[2]}
	for _, c := range []struct {
		key, line string
		at        int
		lines     []string
		sel, foot string
	}{
		{"i", "", 0, ragged, "", "insert"},
		{"X", "", 0, x, "", "insert +"},
		{"", ":2", 1, x, "", "insert +"},
		{"DRAG", ":2", 3, x, "for", "insert +"},
		{"X", "", 0, xx, "", "insert +"},
		{"ESC", "", 0, xx, "", "normal +"},
		{"", ":3", 1, xx, "", "normal +"},
		{".", "", 0, xx, "", "nothing to repeat  normal +"},
	} {
		got := press(outline.Key{Name: c.key, Node: c.line, At: c.at})
		want := shown{"text", c.lines, c.sel, c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s %s %d: %q, want %q", c.key, c.line, c.at,
				got, want)
		}
	}
}

// Shift grows the selection by the motion, its ends where the mode's caret
// sits: on runes in normal, between them in insert, where one shift holds
// one rune. Esc and an undo keep the runes it held.
func TestShift(t *testing.T) {
	_, press := ed(t, ragged[:2])
	x := []string{"X", ragged[1]}
	for _, c := range []struct {
		key       string
		lines     []string
		sel, foot string
	}{
		{"S-RIGHT", ragged[:2], "It", "normal"},
		{"i", ragged[:2], "", "insert"},
		{"S-RIGHT", ragged[:2], "I", "insert"},
		{"C-S-RIGHT", ragged[:2], "Its ", "insert"},
		{"S-END", ragged[:2], ragged[0], "insert"},
		{"X", x, "", "insert +"},
		{"S-DOWN", x, "\nf", "insert +"},
		{"ESC", x, "\nf", "normal +"},
		{"u", ragged[:2], ragged[0], "normal +"},
	} {
		got := press(outline.Key{Name: c.key})
		want := shown{"text", c.lines, c.sel, c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.key, got, want)
		}
	}
}

// y copies the selection and lets it go, so p puts the line below it, and
// esc in normal lets a selection go as space does; ctrl-c copies it and
// keeps it, as a plain editor's copy does.
func TestYank(t *testing.T) {
	_, press := ed(t, ragged[:2])
	put := []string{ragged[0], ragged[0], ragged[1]}
	for _, c := range []struct {
		key       string
		lines     []string
		sel, foot string
	}{
		{"x", ragged[:2], ragged[0] + "\n", "normal"},
		{"y", ragged[:2], "", "normal"},
		{"p", put, "", "normal +"},
		{"x", put, ragged[0] + "\n", "normal +"},
		{"C-c", put, ragged[0] + "\n", "normal +"},
		{"ESC", put, "", "normal +"},
	} {
		got := press(outline.Key{Name: c.key})
		want := shown{"text", c.lines, c.sel, c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.key, got, want)
		}
	}
}

// Y copies from the cursor to the line's end, and the cursor stays.
func TestYankToEnd(t *testing.T) {
	for _, c := range []struct{ keys, line string }{
		{"Y P", ragged[0] + ragged[0]},
		{"w Y P", "Its lines ran short lines ran short"},
	} {
		_, press := ed(t, ragged[:1])
		got := keys(press, strings.Fields(c.keys)...)
		want := shown{"text", []string{c.line}, "", "normal +"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.keys, got, want)
		}
	}
}

// ; finds the last f t F T again its way, and , the other.
func TestFindAgain(t *testing.T) {
	_, press := ed(t, ragged[:1])
	for _, c := range []struct{ keys, sel string }{
		{"f s", "Its"},
		{";", "s lines"},
		{"$ ,", "short"},
		{"0 t s", "It"},
		{";", "ts line"},
	} {
		got := keys(press, strings.Fields(c.keys)...)
		want := shown{"text", ragged[:1], c.sel, "normal"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.keys, got, want)
		}
	}
}

// ' trades the selection for the one left by a jump or let go.
func TestBack(t *testing.T) {
	_, press := ed(t, ragged)
	line := ragged[0] + "\n"
	for _, c := range []struct{ keys, sel string }{
		{"x y", ""},
		{"'", line},
		{"G", ""},
		{"'", line},
	} {
		got := keys(press, strings.Fields(c.keys)...)
		want := shown{"text", ragged, c.sel, "normal"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.keys, got, want)
		}
	}
}

// ~ flips the selection's case and keeps it selected.
func TestFlipCase(t *testing.T) {
	_, press := ed(t, ragged[:1])
	for _, c := range []struct{ keys, line string }{
		{"x ~", "iTS LINES RAN SHORT"},
		{".", ragged[0]},
	} {
		got := keys(press, strings.Fields(c.keys)...)
		want := shown{"text", []string{c.line}, c.line + "\n",
			"normal +"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.keys, got, want)
		}
	}
}

// In extend, o trades the selection's ends.
func TestSwapEnds(t *testing.T) {
	for _, c := range []struct{ keys, sel string }{
		{"w w v h", " lines"},
		{"w w v o h", "s lines "},
	} {
		_, press := ed(t, ragged[:1])
		got := keys(press, strings.Fields(c.keys)...)
		want := shown{"text", ragged[:1], c.sel, "extend"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.keys, got, want)
		}
	}
}

// In insert a plain editor's keys move, select and delete as in one: an
// arrow puts the caret at a selection's end on its side, ctrl moves a word,
// and delete takes what is after the caret, a line's break joining the
// next line on.
func TestPlainKeys(t *testing.T) {
	_, press := ed(t, ragged[:2])
	l := []string{"Its ines ran short", ragged[1]}
	joined := []string{l[0] + ragged[1]}
	for _, c := range []struct {
		key       string
		lines     []string
		sel, foot string
	}{
		{"i", ragged[:2], "", "insert"},
		{"C-RIGHT", ragged[:2], "", "insert"},
		{"S-END", ragged[:2], "lines ran short", "insert"},
		{"LEFT", ragged[:2], "", "insert"},
		{"DELETE", l, "", "insert +"},
		{"END", l, "", "insert +"},
		{"DELETE", joined, "", "insert +"},
		{"C-a", joined, joined[0], "insert +"},
		{"DELETE", []string{""}, "", "insert +"},
	} {
		got := press(outline.Key{Name: c.key})
		want := shown{"text", c.lines, c.sel, c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.key, got, want)
		}
	}
}

// In insert ctrl and an arrow, backspace or delete go a word along the line,
// and from its start or end across its break.
func TestWords(t *testing.T) {
	_, press := ed(t, ragged[:2])
	cut := []string{"lines ran short", ragged[1]}
	short := []string{"lines ran ", ragged[1]}
	joined := []string{short[0] + ragged[1]}
	for _, c := range []struct {
		key       string
		lines     []string
		sel, foot string
	}{
		{"i", ragged[:2], "", "insert"},
		{"C-DELETE", cut, "", "insert +"},
		{"END", cut, "", "insert +"},
		{"C-BACKSPACE", short, "", "insert +"},
		{"C-RIGHT", short, "", "insert +"},
		{"C-BACKSPACE", joined, "", "insert +"},
		{"C-S-LEFT", joined, "ran ", "insert +"},
	} {
		got := press(outline.Key{Name: c.key})
		want := shown{"text", c.lines, c.sel, c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.key, got, want)
		}
	}
}

// A middle click pastes where it falls, past a line's end too, in either mode.
func TestPasteWhereItFalls(t *testing.T) {
	pasted := []string{ragged[0] + " by hand"}
	for _, c := range []struct {
		keys []string // pressed first
		foot string
	}{
		{nil, "normal +"},
		{[]string{"i"}, "insert +"},
	} {
		_, press := ed(t, ragged[:1])
		keys(press, c.keys...)
		got := press(outline.Key{Name: "PASTE", Node: ":1", At: 30,
			Text: " by hand"})
		want := shown{"text", pasted, "", c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %q, want %q", c.keys, got, want)
		}
	}
}

// = refills the paragraph the caret is in and leaves its lines selected.
func TestReflow(t *testing.T) {
	_, press := ed(t, ragged)
	all := strings.Join(filled, "\n") + "\n"
	for _, c := range []struct {
		keys      []string
		lines     []string
		sel, foot string
	}{
		{[]string{"j", "="}, filled, all, "normal +"},
		{[]string{"="}, filled, all, "filled already  normal +"},
		{[]string{"u"}, ragged, "", "normal +"},
	} {
		got := keys(press, c.keys...)
		want := shown{"text", c.lines, c.sel, c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.keys, got, want)
		}
	}
}

// In a program = refills a comment, behind its mark, and no code.
func TestReflowComment(t *testing.T) {
	// the least of `outline/testdata/program`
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
	press := on(t, file)
	comment := strings.Join(refilled[2:4], "\n") + "\n"
	for _, c := range []struct {
		keys      []string
		lines     []string
		sel, foot string
	}{
		{[]string{"="}, program, "", "nothing here to refill  normal"},
		{[]string{"j", "j", "="}, refilled, comment, "normal +"},
	} {
		got := keys(press, c.keys...)
		want := shown{"text", c.lines, c.sel, c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.keys, got, want)
		}
	}
}

// ed -f follows cur as fm's cursor moves: onto a file it edits, and onto
// a folder with no README it lets the file go for an empty buffer, rather
// than show the one the cursor left. Any key, a size here, has it look.
func TestChase(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, "note")
	os.WriteFile(file, []byte(ragged[0]+"\n"), 0o644)
	cur := filepath.Join(home, ".config", "sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	os.WriteFile(cur, []byte(file+"\n"), 0o644)
	press := on(t, "", "HOME="+home)
	for _, c := range []struct {
		cur   string
		lines []string
		foot  string
	}{
		{dir, []string{""}, "cur names nothing ed edits  normal"},
		{file, ragged[:1], "normal"},
	} {
		os.WriteFile(cur, []byte(c.cur+"\n"), 0o644)
		got := keys(press, "RESIZE")
		want := shown{"text", c.lines, "", c.foot}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.cur, got, want)
		}
	}
}

// In a frame ed marks its work unsaved from an edit until a save or its end.
func TestFrame(t *testing.T) {
	home := t.TempDir()
	mark := filepath.Join(home, ".config", "sys", "unsaved", "none")
	text := filepath.Join(home, ".config", "sys", "text", "none")
	for _, p := range []string{mark, text} {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("/left/by/a/killed/ed\n"), 0o644)
	}
	t.Run("slot", func(t *testing.T) {
		file, press := ed(t, ragged[:1], "HOME="+home, "STUDIO=ed")
		named := file + "\n"
		for _, c := range []struct{ key, foot, mark, text string }{
			{"q", "q in fm ends the frame  normal", "", ""},
			{"d", "normal +", named, "ts lines ran short\n"},
			{"d", "normal +", named, "s lines ran short\n"},
			{"s", "wrote " + file + "  normal", "", ""},
			{"d", "normal +", named, " lines ran short\n"},
		} {
			foot := keys(press, c.key).foot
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
		keys(on(t, other), "i", "X", "ESC", "s")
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

// In a frame Tab runs l, told the slot, typing nothing; outside, ed says so.
func TestTab(t *testing.T) {
	bin, ran := t.TempDir(), filepath.Join(t.TempDir(), "ran")
	os.WriteFile(filepath.Join(bin, "l"),
		[]byte("#!/bin/sh\necho \"$STUDIO\" >"+ran+"\n"), 0o755)
	path := "PATH=" + bin + ":" + os.Getenv("PATH")
	for _, c := range []struct{ slot, foot, told string }{
		{"view", "normal", "view\n"},
		{"", "no tabs outside a frame  normal", ""},
	} {
		os.Remove(ran)
		_, press := ed(t, ragged[:1], path, "STUDIO="+c.slot)
		got := keys(press, "TAB")
		want := shown{"text", ragged[:1], "", c.foot}
		settled(func() bool { return read(ran) == c.told })
		if !reflect.DeepEqual(got, want) || read(ran) != c.told {
			t.Errorf("%q: %q, l told %q; want %q, %q", c.slot, got,
				read(ran), want, c.told)
		}
	}
}

// A hang-up, as the frame's end gives ed's pane, takes its marks with it.
func TestHangup(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(t.TempDir(), "note")
	os.WriteFile(file, []byte(ragged[0]+"\n"), 0o644)
	c := exec.Command(built(t), "-s", file)
	c.Env = append(os.Environ(), "HOME="+home, "TMUX_PANE=",
		"STUDIO=view")
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		for b := make([]byte, 4096); ; {
			if _, err := out.Read(b); err != nil {
				return
			}
		}
	}()
	enc := json.NewEncoder(in)
	enc.Encode(map[string]outline.Key{"key": {Name: "d"}})
	mark := filepath.Join(home, ".config", "sys", "unsaved", "none")
	text := filepath.Join(home, ".config", "sys", "text", "none")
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

// onTerm is ed on a terminal, st's as vt keeps it, on a file holding lines:
// a way to have st send ed what a person does (types, or a key), and the
// screen's first lines, as many as the file has.
func onTerm(t *testing.T, lines []string) (send func(func(*vt.Term)),
	shown func() []string) {
	file := filepath.Join(t.TempDir(), "note")
	os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	c := exec.Command(built(t), file)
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
	send = func(do func(*vt.Term)) {
		mu.Lock()
		defer mu.Unlock()
		do(screen)
	}
	shown = func() []string {
		mu.Lock()
		defer mu.Unlock()
		var rows []string
		for y := range lines {
			var s strings.Builder
			for _, c := range screen.Line(y) {
				s.WriteRune(c.Rune)
			}
			rows = append(rows, strings.TrimRight(s.String(), " "))
		}
		return rows
	}
	return send, shown
}

// types is text typed at a terminal, as st sends it.
func types(text string) func(*vt.Term) {
	return func(st *vt.Term) {
		for _, r := range text {
			st.Type(r, 0)
		}
	}
}

// On a terminal ed draws each line after a gutter of one blank column,
// the cursor's line as the rest.
func TestMargin(t *testing.T) {
	send, shown := onTerm(t, ragged)
	in := []string{" " + ragged[0], " " + ragged[1], " " + ragged[2]}
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"", in},
		{"j", in},
	} {
		send(types(c.key))
		if !settled(func() bool {
			return reflect.DeepEqual(shown(), c.want)
		}) {
			t.Errorf("%q: %q, want %q", c.key, shown(), c.want)
		}
	}
}

// On st's terminal ed has the keys sent as xterm sends them, so home, end
// and delete reach it by their names, shift with them: shift and end
// selects to the line's end, which X types over, and after home delete
// takes the X. Ctrl and backspace is the byte the terminal's backspace is
// not, and takes a word.
func TestTermKeys(t *testing.T) {
	send, shown := onTerm(t, ragged[:1])
	key := func(k vt.Key, m vt.Mod) func(*vt.Term) {
		return func(st *vt.Term) { st.Key(k, m) }
	}
	for _, c := range []struct {
		what string
		do   func(*vt.Term)
		want []string
	}{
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
	} {
		send(c.do)
		if !settled(func() bool {
			return reflect.DeepEqual(shown(), c.want)
		}) {
			t.Errorf("%s: %q, want %q", c.what, shown(), c.want)
		}
	}
}
