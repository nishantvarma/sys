// Package test drives ed as a host does, through its stream (ed -s): keys,
// clicks and drags go in as JSON lines and what it shows comes back, so a
// check reads the lines and the mode a person would see. What ed draws
// itself, its check runs ed on a terminal.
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
// compiled, once for every test, into a folder that goes with them.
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
// ./build does, and names it there.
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
// lines; the text selected, a break as \n; and its foot, the bottom line,
// its word and then its state, the mode and + while unsaved.
type shown struct {
	kind  string
	lines []string
	sel   string
	foot  string
}

// press is a way to press keys in ed, in turn, which answers with what
// ed shows after the last.
type press func(...outline.Key) shown

// ed is ed -s on a file holding lines, env the last of its environment,
// and a way to press keys in it (on).
func ed(t *testing.T, lines []string, env ...string) (string, press) {
	file := filepath.Join(t.TempDir(), "note")
	os.WriteFile(file, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	p, _ := on(t, file, env...)
	return file, p
}

// on is ed -s on the file as it is, outside a frame unless env says one:
// a way to press keys in it, and its process. A key on a line names it
// from 1, as :1. With no file it is ed -s -f, on what cur names.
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
	return func(ks ...outline.Key) shown {
		var s shown
		for _, k := range ks {
			if k.Node != "" {
				k.Node = file + k.Node
			}
			enc.Encode(map[string]outline.Key{"key": k})
			s = next()
		}
		return s
	}, c
}

// keys is keys named, a letter or a name as tty spells it.
func keys(names ...string) []outline.Key {
	var ks []outline.Key
	for _, n := range names {
		ks = append(ks, outline.Key{Name: n})
	}
	return ks
}

// at is key name on rune r of line :n, a click where it has no name.
func at(name, line string, r int) []outline.Key {
	return []outline.Key{{Name: name, Node: line, At: r}}
}

// step is keys pressed, and what ed shows after, a text: its lines, the
// text selected and its foot.
type step struct {
	keys      []outline.Key
	lines     []string
	sel, foot string
}

// walk presses each step's keys in turn, and says where what ed shows is
// not the step's.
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

// In insert, ctrl-z and ctrl-y step a change at a time, a redo's own too.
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

// . types no insert a drag was part of: the mouse's part of it is no key.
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

// Shift grows the selection by the motion, its ends where the mode's caret
// sits: on runes in normal, between them in insert, where one shift holds
// one rune. Esc and an undo keep the runes it held.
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

// y copies the selection and lets it go, so p puts the line below it, and
// esc in normal lets a selection go as space does; ctrl-c copies it and
// keeps it, as a plain editor's copy does.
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

// ; finds the last f t F T again its way, and , the other.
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

// In insert a plain editor's keys move, select and delete as in one: an
// arrow puts the caret at a selection's end on its side, ctrl moves a word,
// and delete takes what is after the caret, a line's break joining the
// next line on.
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

// In insert ctrl and an arrow, backspace or delete go a word along the line,
// and from its start or end across its break.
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
	press, _ := on(t, file)
	comment := strings.Join(refilled[2:4], "\n") + "\n"
	walk(t, press, []step{
		{keys("="), program, "", "nothing here to refill  normal"},
		{keys("j", "j", "="), refilled, comment, "normal +"},
	})
}

// ed -f follows cur as fm's cursor moves: onto a file it edits, and onto
// a folder with no README it lets the file go for an empty buffer, rather
// than show the one the cursor left. Any key, a size here, has it look.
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
			{"q", "q in fm ends the frame  normal", "", ""},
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

// In a frame Tab runs l last, told the slot, typing nothing; outside, ed
// says so.
func TestTab(t *testing.T) {
	bin, ran := t.TempDir(), filepath.Join(t.TempDir(), "ran")
	os.WriteFile(filepath.Join(bin, "l"),
		[]byte("#!/bin/sh\necho \"$STUDIO $*\" >"+ran+"\n"), 0o755)
	path := "PATH=" + bin + ":" + os.Getenv("PATH")
	for _, c := range []struct{ slot, foot, told string }{
		{"view", "normal", "view last\n"},
		{"", "no tabs outside a frame  normal", ""},
	} {
		os.Remove(ran)
		_, press := ed(t, ragged[:1], path, "STUDIO="+c.slot)
		got := press(keys("TAB")...)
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

// act is a thing done at st's terminal, named, and the screen's first
// lines once ed has drawn what it does.
type act struct {
	what string
	do   func(*vt.Term)
	want []string
}

// onTerm is ed on a terminal, st's as vt keeps it, on a file holding
// lines, and each act done there in turn: st sends ed what a person does,
// types or a key, and the screen shows, as many lines as the file has.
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
				s.WriteRune(c.Rune)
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

// types is text typed at a terminal, as st sends it.
func types(text string) func(*vt.Term) {
	return func(st *vt.Term) {
		for _, r := range text {
			st.Type(r, 0)
		}
	}
}

// key is a key pressed at a terminal, the modifiers m held.
func key(k vt.Key, m vt.Mod) func(*vt.Term) {
	return func(st *vt.Term) { st.Key(k, m) }
}

// On st's terminal ed has the keys sent as xterm sends them, so home, end
// and delete reach it by their names, shift with them: shift and end
// selects to the line's end, which X types over, and after home delete
// takes the X. Ctrl and backspace is the byte the terminal's backspace is
// not, and takes a word.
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
