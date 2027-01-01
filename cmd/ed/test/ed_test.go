// Package test drives ed as a host does, through its stream (ed -s): keys,
// clicks and drags go in as JSON lines, and what ed shows comes back, so a
// check reads the lines and the mode a person would see. What ed draws
// itself is checked on a terminal (onTerm).
package test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/state"
	"sys/lib/tree"
	"sys/lib/vt"
)

// ragged is the first paragraph of the canonical note, its lines run short
// and long (`lib/lang/test/testdata/ragged/note`), and filled is what =
// makes of it (`lib/lang/test/testdata/filled/note`). Each test edits
// ragged, or the least of it.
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

// noteFile is the name each test gives the file it edits, and the one ed's
// status line shows after ~/ for a file of the home.
const noteFile = "note"

// the terminal most tests give ed (onTerm): its last row is the status line.
const cols, high = 100, 8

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
			return "", fmt.Errorf("%s: %v: %s",
				strings.Join(c[1:], " "), err, out)
		}
	}
	return bin, nil
}

// shown is what ed drew last: the kind of tree, a text or its keys; its
// lines; the text selected; its foot, ed's message and then its state, the
// mode and + while unsaved, or what it asks, or ended; and the lines sent for
// it, where the others stand (tree.Stand). copied is what it copied before.
type shown struct {
	kind   string
	lines  []string
	sel    string
	foot   string
	sent   []string
	copied tree.Clip
}

// ended is ed's foot once it has ended, and shows nothing more.
const ended = "(ended)"

// answer is no key: its text is the line ed asks for. Nor is woken: ed draws
// by itself, for what it follows changed.
const answer, woken = "ANSWER", "WAKE"

type press func(...tree.Key) shown

// ed starts ed -s on a new file holding lines, with env last in its
// environment, and returns the file and a way to press keys in it (on).
func ed(t *testing.T, lines []string, env ...string) (string, press) {
	file := filepath.Join(t.TempDir(), noteFile)
	os.WriteFile(file, []byte(text(lines...)), 0o644)
	p, _ := on(t, file, env...)
	return file, p
}

// on starts ed -s on the file as it is, off a desk unless env names one, and
// returns a way to press keys in it and its process. A key names a line from
// 1, as :1, or as . the text. With no file it starts ed on what cur names.
func on(t *testing.T, file string, env ...string) (press, *exec.Cmd) {
	args := []string{"-s", file}
	if file == "" {
		args = []string{"-s"}
	}
	c := exec.Command(built, args...)
	c.Env = append(os.Environ(), "HOME="+t.TempDir(), "TMUX_PANE=",
		"FR=", "DISPLAY=")
	c.Env = append(c.Env, env...)
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); c.Wait() })
	dec := json.NewDecoder(bufio.NewReader(out))
	enc := json.NewEncoder(in)
	drawn := &tree.Node{} // the tree ed drew last, its id the file
	var s shown
	next := func() {
		// a message that draws nothing, such as a copy's, comes before
		// the draw, and so does one that says what | runs
		var m tree.Msg
		var copied tree.Clip
		for m.Draw == nil || strings.HasPrefix(m.Draw.Status, "| ") {
			m = tree.Msg{}
			switch err := dec.Decode(&m); {
			case err == io.EOF:
				s.foot = ended
				return
			case err != nil:
				t.Fatal(err)
			case m.Ask != nil:
				s.foot = m.Ask.Prompt
				return
			case m.Copy != nil:
				copied = *m.Copy
			}
		}
		d := m.Draw
		s = shown{kind: d.Tree.Kind, copied: copied}
		for _, l := range d.Tree.Kids {
			s.sent = append(s.sent, l.Text)
		}
		drawn = d.Onto(drawn)
		for _, l := range drawn.Kids {
			s.lines = append(s.lines, l.Text)
			for _, r := range l.Runs {
				if r.Sel {
					s.sel += r.Text
				}
			}
		}
		s.foot = strings.TrimSpace(d.Status + "  " +
			strings.Join(d.State, " "))
	}
	next()
	return func(ks ...tree.Key) shown {
		for _, k := range ks {
			if k.Node != "" {
				k.Node = drawn.ID + strings.TrimPrefix(k.Node,
					".")
			}
			switch k.Name {
			case woken:
			case answer:
				enc.Encode(tree.Msg{Answer: &tree.Answer{
					Text: k.Text, OK: true}})
			default:
				enc.Encode(tree.Msg{Key: &k})
			}
			next()
		}
		return s
	}, c
}

func keys(names ...string) []tree.Key {
	var ks []tree.Key
	for _, n := range names {
		ks = append(ks, tree.Key{Name: n})
	}
	return ks
}

// piped is | and the command it is answered with.
func piped(command string) []tree.Key {
	return append(keys("|"), tree.Key{Name: answer, Text: command})
}

// said is a verb said in a message, with no key: of the lines node names, such
// as :1,2, and with the text it would ask for.
func said(verb, node, text string) []tree.Key {
	return []tree.Key{{Verb: verb, Node: node, Text: text}}
}

// at is the key name on rune r of line, such as :1; with no name it is a
// click.
func at(name, line string, r int) []tree.Key {
	return []tree.Key{{Name: name, Node: line, At: r}}
}

// step is keys to press and what ed shows after them.
type step struct {
	keys      []tree.Key
	lines     []string
	sel, foot string
}

// walk presses each step's keys in turn, and reports where what ed shows
// is not the step's.
func walk(t *testing.T, press press, steps []step) {
	t.Helper()
	for _, s := range steps {
		got := press(s.keys...)
		want := shown{"text", s.lines, s.sel, s.foot, got.sent,
			got.copied}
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

// doubles is texts, each with a | before the rune double clicked, and what
// that selects.
type doubles []struct{ on, sel string }

// try clicks each in insert as in normal.
func (ds doubles) try(t *testing.T) {
	t.Helper()
	for _, d := range ds {
		before, after, _ := strings.Cut(d.on, "|")
		above := strings.Split(before, NL)
		last := len(above) - 1
		click := at("DOUBLE", fmt.Sprintf(":%d", last+1),
			len(above[last])+1)
		for _, mode := range [][]tree.Key{nil, keys("i")} {
			_, press := ed(t, strings.Split(before+after, NL))
			got := press(append(mode, click...)...)
			if got.sel != d.sel {
				t.Errorf("%s, %s: %q, want %q", d.on, got.foot,
					got.sel, d.sel)
			}
		}
	}
}

// A double click takes the word, and nothing on a blank.
func TestDouble(t *testing.T) {
	doubles{
		{"Its l|ines ran short", "lines"},
		{"Its| lines ran short", ""},
		{"Its (l|ines ran) short", "lines"},
	}.try(t)
}

// On either end of a pair it takes what the pair holds.
func TestDoublePair(t *testing.T) {
	doubles{
		{"Its |(lines (ran) short)", "lines (ran) short"},
		{"Its (lines (ran) short|)", "lines (ran) short"},
		{"Its |<lines ran> short", "lines ran"},
		{"'Its' lines |'ran short'", "ran short"},
		{`"Its|" lines "ran short"`, "Its"},
	}.try(t)
}

// Over lines that is whole lines, where the ends have theirs to themselves.
func TestDoubleBlock(t *testing.T) {
	doubles{
		{lines("Its |{", "  lines", "  ran", "  } short"),
			text("  lines", "  ran")},
		{lines("Its {", "  lines", "  ran", "  |} short"),
			text("  lines", "  ran")},
		{lines("Its |(lines", "ran) short"), lines("lines", "ran")},
	}.try(t)
}

// One that pairs with none, a quote or a < with none on its line, or a pair
// that holds nothing, is a word of marks.
func TestDoubleAlone(t *testing.T) {
	doubles{
		{"Its lines |(ran short", "("},
		{lines("Its lines|'", "ran' short"), "'"},
		{lines("Its |< lines", "ran > short"), "<"},
		{"Its lines(|'') ran short", "('')"},
	}.try(t)
}

// After a double click the cursor is at the end pressed, and after a triple
// one at the line's start, so that what shows stays.
func TestClickCursor(t *testing.T) {
	was := []string{"Its (lines ran) short"}
	for _, c := range []struct {
		click string
		on    int
		sel   string
		left  string // once the letter at the cursor is deleted
	}{
		{"DOUBLE", 5, "lines ran", "Its (ines ran) short"},
		{"DOUBLE", 15, "lines ran", "Its (lines ra) short"},
		{"TRIPLE", 15, text(was[0]), "ts (lines ran) short"},
	} {
		_, press := ed(t, was)
		walk(t, press, []step{
			{at(c.click, ":1", c.on), was, c.sel, "normal"},
			{keys(" "), was, "", "normal"},
			{keys("d"), []string{c.left}, "", "normal +"},
		})
	}
}

// . takes the word where a click put the cursor since, as after w it takes the
// next.
func TestRepeatDouble(t *testing.T) {
	_, press := ed(t, ragged[:1])
	one, two := []string{"Its  ran short"}, []string{"Its  ran "}
	walk(t, press, []step{
		{at("DOUBLE", ":1", 5), ragged[:1], "lines", "normal"},
		{keys("d"), one, "", "normal +"},
		{at("", ":1", 10), one, "", "normal +"},
		{keys("."), two, "", "normal +"},
	})
}

// A triple click takes the line, in insert without its break, so that what is
// typed takes its place, on a blank line too.
func TestTriple(t *testing.T) {
	_, press := ed(t, []string{ragged[0], "", ragged[1]})
	x := []string{"X", "", ragged[1]}
	xy := []string{"X", "Y", ragged[1]}
	was := []string{ragged[0], "", ragged[1]}
	walk(t, press, []step{
		{at("TRIPLE", ":1", 5), was, text(ragged[0]), "normal"},
		{keys("i"), was, "", "insert"},
		{at("TRIPLE", ":1", 5), was, ragged[0], "insert"},
		{keys("X"), x, "", "insert +"},
		{at("TRIPLE", ":2", 1), x, "", "insert +"},
		{keys("Y"), xy, "", "insert +"},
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
		{keys("C-z"), ragged[:1], "", "normal"},
		{keys("i"), ragged[:1], "", "insert"},
		{keys("ESC"), ragged[:1], "", "normal"},
		{keys("u"), ragged[:1], "", "nothing to undo  normal"},
	})
}

// In insert, ctrl-z and ctrl-y step one change at a time, and what is
// typed after a redo, or past a click or an arrow, is a change of its own.
func TestUndoInInsert(t *testing.T) {
	_, press := ed(t, ragged[:1])
	x := []string{"X" + ragged[0]}
	walk(t, press, []step{
		{keys("i"), ragged[:1], "", "insert"},
		{keys("X"), x, "", "insert +"},
		{keys("C-z"), ragged[:1], "", "insert"},
		{keys("C-y"), x, "", "insert +"},
		{keys("Y"), []string{"XY" + ragged[0]}, "", "insert +"},
		{keys("C-z"), x, "", "insert +"},
		{at("", ":1", 0), x, "", "insert +"},
		{keys("Y"), []string{"YX" + ragged[0]}, "", "insert +"},
		{at("", ":1", 0), []string{"YX" + ragged[0]}, "", "insert +"},
		{keys("Z"), []string{"ZYX" + ragged[0]}, "", "insert +"},
		{keys("C-z"), []string{"YX" + ragged[0]}, "", "insert +"},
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

// Nor one with a middle click in it, whose paste fell where the mouse was.
func TestRepeatSkipsPaste(t *testing.T) {
	_, press := ed(t, ragged[:2])
	x := []string{"X" + ragged[0], ragged[1]}
	xx := []string{x[0], "by X" + ragged[1]}
	walk(t, press, []step{
		{keys("i", "X"), x, "", "insert +"},
		{[]tree.Key{{Name: "PASTE", Node: ":2", At: 1,
			Text: "by "}}, []string{x[0], "by " + ragged[1]}, "",
			"insert +"},
		{keys("X", "ESC"), xx, "", "normal +"},
		{keys("."), xx, "", "nothing to repeat  normal +"},
	})
}

// A word again is the next one, and none of the last; the other way starts at
// the cursor, and with no word left the last stays. A word of one letter is a
// word too, and none takes a line's break.
func TestWordAgain(t *testing.T) {
	for _, c := range []struct{ said, sel string }{
		{"w w", "be "},
		{"3 w", "a "},
		{"e e", " be"},
		{"e w", "be "},
		{"l l w", "be "},
		{"$ b b", "be "},
		{"$ b b w", "be "},
		{"$ w", "y"},
		{"$ w w", "a "},
		{"$ e", "a"},
		{"j b", "by"},
		{"w w b", "be "},
		{"x w", "a "},
		{"G $ b w", "by"},
		{"G w w w w", "by"},
		{"G e e e e", " by"},
		{"v w w", "to be "},
	} {
		_, press := ed(t, []string{"to be a be by", "a be by"})
		got := press(keys(strings.Fields(c.said)...)...).sel
		if got != c.sel {
			t.Errorf("%s: %q, want %q", c.said, got, c.sel)
		}
	}
}

// In code a bracket or a name of one letter is a word by itself, and no word
// takes a line's indent.
func TestWordInCode(t *testing.T) {
	for _, c := range []struct{ said, sel string }{
		{"w w", "("},
		{"3 w", "a"},
		{"4 w", ", "},
		{"G $ b b", ")"},
	} {
		_, press := ed(t, []string{"be(a, by)", "  to"})
		got := press(keys(strings.Fields(c.said)...)...).sel
		if got != c.sel {
			t.Errorf("%s: %q, want %q", c.said, got, c.sel)
		}
	}
}

// . says the last change again: on what is selected, its verb. With nothing
// selected, d says its noun too, once, and c the search; a noun that finds
// nothing leaves the text alone.
func TestRepeat(t *testing.T) {
	for _, c := range []struct{ said, left string }{
		{"w d .", "a be by|a be by"},
		{"w d w .", "a be by|a be by"},
		{"$ w d w .", "to be a be |a be by"},
		{"w d 2 .", "be by|a be by"},
		{"v w w d .", "by|a be by"},
		{"f b d .", "e by|a be by"},
		{"$ b d .", "to be a |a be by"},
		{"x d .", ""},
		{"x j d k .", ""},
		{"l l l e * c X ESC .", "to be a X by|a X by"},
		{"l l l e * c X ESC . . .", "to X a X by|a X by"},
		{"l l l e * c X ESC n 2 .", "to X a X by|a X by"},
		{"e e e * c X ESC .", "to be X be by|X be by"},
		{"w c X ESC .", "X be a be by|a be by"},
		{"w i X ESC l .", "XXto be a be by|a be by"},
		{"i X LEFT LEFT Y ESC .", "YXYXto be a be by|a be by"},
	} {
		_, press := ed(t, []string{"to be a be by", "a be by"})
		got := strings.Join(press(
			keys(strings.Fields(c.said)...)...).lines, "|")
		if got != c.left {
			t.Errorf("%s: %q, want %q", c.said, got, c.left)
		}
	}
}

// . types again the letter r was given, and asks for none.
func TestRepeatReplace(t *testing.T) {
	_, press := ed(t, ragged[:1])
	walk(t, press, []step{
		{keys("r", "X"), []string{"Xts lines ran short"}, "",
			"normal +"},
		{keys("l", "."), []string{"XXs lines ran short"}, "",
			"normal +"},
	})
}

// Q to Q is one change, and . says all of it again, what / was given too, as
// often as a count says, and stops where a search finds nothing.
func TestRecord(t *testing.T) {
	slash := tree.Key{Name: "/"}
	be := tree.Key{Name: answer, Text: "be"}
	one := []string{"to X. a be by", "a be by"}
	two := []string{"to X. a X. by", "a be by"}
	all := []string{"to X. a X. by", "a X. by"}
	said := slices.Concat(keys("Q"), []tree.Key{slash, be},
		keys("c", "X", "ESC", "a", ".", "ESC"))
	_, press := ed(t, []string{"to be a be by", "a be by"})
	walk(t, press, []step{
		{said, one, "", "normal recording +"},
		{keys("Q"), one, "", "normal +"},
		{keys("."), two, "", "normal +"},
		{keys("9", "."), all, "", "not found: be  normal +"},
	})
}

// It stops too where a move has nowhere to go, and piles nothing up there.
func TestRecordEnds(t *testing.T) {
	for _, c := range []struct {
		said string
		left []string
	}{
		{"Q i X ESC j Q 9 .", []string{"Xto be", "Xa by"}},
		{"Q ~ l Q 9 9 .", []string{"TO BE", "A BY"}},
		{"Q e c X ESC Q 9 .", []string{"X X", "X X"}},
	} {
		_, press := ed(t, []string{"to be", "a by"})
		walk(t, press, []step{{keys(strings.Fields(c.said)...),
			c.left, "", "no more to repeat  normal +"}})
	}
}

// A . between Q and Q is recorded as the keys it says.
func TestRecordRepeat(t *testing.T) {
	_, press := ed(t, []string{"to be a be by", "a be by"})
	walk(t, press, []step{
		{keys("w", "d", "Q", ".", "$", "x", "J", "Q"),
			[]string{"a be by a be by"}, "", "normal +"},
	})
}

// A verb that finds nothing to change leaves no undo behind, so u takes back
// the edit before it.
func TestUndoSkipsNothing(t *testing.T) {
	d := []string{"ts lines ran short", ""}
	for _, s := range []step{
		{keys("d", "<", "u"), []string{ragged[0], ""}, "", "normal"},
		{keys("d", "G", ">", "u"), []string{ragged[0], ""}, "",
			"normal"},
		{keys("d", "G", "~", "u"), []string{ragged[0], ""}, "",
			"normal"},
		{keys("X", "X", "X", "u"), []string{ragged[0], ""},
			text(ragged[0]), "normal"},
		{keys("d", "u", "<", "U"), d, "", "normal +"},
		{keys("d", "i", "BACKSPACE", "ESC", "u"),
			[]string{ragged[0], ""}, "", "normal"},
	} {
		_, press := ed(t, []string{ragged[0], ""})
		walk(t, press, []step{s})
	}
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
		{keys("ESC"), ragged[:2], "I", "normal"},
		{keys("i", "C-S-RIGHT"), ragged[:2], "Its ", "insert"},
		{keys("S-END"), ragged[:2], ragged[0], "insert"},
		{keys("DOWN"), ragged[:2], "", "insert"},
		{keys("UP", "HOME", "S-END"), ragged[:2], ragged[0], "insert"},
		{keys("X"), x, "", "insert +"},
		{keys("S-DOWN"), x, lines("", "f"), "insert + 2 lines"},
		{keys("ESC"), x, lines("", "f"), "normal + 2 lines"},
		{keys("u"), ragged[:2], ragged[0], "normal"},
	})
}

// y copies the selection and lets it go, so p puts the line below it. Esc
// in normal lets a selection go, as space does. ctrl-c copies it and keeps
// it, as a plain editor's copy does.
func TestYank(t *testing.T) {
	_, press := ed(t, ragged[:2])
	put := []string{ragged[0], ragged[0], ragged[1]}
	walk(t, press, []step{
		{keys("x"), ragged[:2], text(ragged[0]), "normal"},
		{keys("y"), ragged[:2], "", "normal"},
		{keys("p"), put, "", "normal +"},
		{keys("x"), put, text(ragged[0]), "normal +"},
		{keys("C-c"), put, text(ragged[0]), "normal +"},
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

// x takes the line, again one more, and at the text's last line it stays. %
// takes them all.
func TestSelectLine(t *testing.T) {
	_, press := ed(t, ragged)
	two := text(ragged[1:]...)
	walk(t, press, []step{
		{keys("j", "x"), ragged, text(ragged[1]), "normal"},
		{keys("x"), ragged, two, "normal 2 lines"},
		{keys("x"), ragged, two, "normal 2 lines"},
		{keys("%"), ragged, text(ragged...), "normal 3 lines"},
	})
}

// Lines are carried whole and grow by whole lines, a blank one like any other,
// and an edit ends v.
func TestLines(t *testing.T) {
	lines := []string{"to be", "a by", "", "by"}
	for _, c := range []struct{ said, sel string }{
		{"x v j", text("to be", "a by")},
		{"x v G", text(lines...)},
		{"G x v g", text(lines...)},
		{"x S-DOWN", text("to be", "a by")},
		{"G $ x S-UP S-UP", text("a by", "", "by")},
		{"x C-S-END", text(lines...)},
		{"G x v {", text("", "by")},
		{"x j j", text("")},
		{"x j j j", text("by")},
		{"j j x", text("")},
		{"x v j ~ j", text("A BY", "")},
		{"G x S-UP d . u", text("to be", "a by")},
	} {
		_, press := ed(t, lines)
		got := press(keys(strings.Fields(c.said)...)...).sel
		if got != c.sel {
			t.Errorf("%s: %q, want %q", c.said, got, c.sel)
		}
	}
}

// } selects to the blank line past a paragraph, or all of the last one, and {
// from a line's start the lines above it. Again it is the next paragraph and
// none of the last, and with none left the last stays. c and | leave the blank
// line, as they do the space past a word, and d takes it.
func TestParagraph(t *testing.T) {
	for _, s := range []step{
		{keys("}", "c", "X"), []string{"X", "", "by", "to"}, "",
			"insert +"},
		{append(keys("}"), piped("tac")...),
			[]string{"a by", "to be", "", "by", "to"},
			text("a by", "to be"), "normal + 2 lines"},
		{keys("}", "d"), []string{"by", "to"}, "", "normal +"},
		{keys("}", "}", "}", "d"), []string{"to be", "a by", ""}, "",
			"normal +"},
		{keys("G", "{", "d"), []string{"to be", "a by", "to"}, "",
			"normal +"},
		{keys("$", "{", "d"), []string{"", "a by", "", "by", "to"}, "",
			"normal +"},
	} {
		_, press := ed(t, []string{"to be", "a by", "", "by", "to"})
		walk(t, press, []step{s})
	}
}

// In normal the caret sits on a rune, so d takes the line's last one, and not
// its break, where a selection let go, an undo, an esc or ' leaves the caret
// at the line's end.
func TestCaretOnRune(t *testing.T) {
	cut := []string{"Its lines ran shor", ragged[1]}
	for _, s := range []step{
		{keys("x", " ", "d"), cut, "", "normal +"},
		{keys("x", "y", "d"), cut, "", "normal +"},
		{keys("A", "X", "ESC", "u", "d"), cut, "", "normal +"},
		{keys("i", "END", "S-RIGHT", "ESC", "d"), cut, "", "normal +"},
		{keys("$", "G", "k", "d", "'", "d"),
			[]string{"ts lines ran shor", ragged[1]}, "",
			"normal +"},
	} {
		_, press := ed(t, ragged[:2])
		walk(t, press, []step{s})
	}
}

// D, C and Y take what is left of the line, and after x, which ends on the
// break, nothing is.
func TestToLineEnd(t *testing.T) {
	added := []string{ragged[0] + "X", ragged[1]}
	for _, s := range []step{
		{keys("w", "D"), []string{"Its", ragged[1]}, "", "normal +"},
		{keys("x", "D"), ragged[:2], text(ragged[0]), "normal"},
		{keys("x", "C", "X"), added, "", "insert +"},
		{keys("x", "Y", "p"), ragged[:2], "",
			"nothing copied  normal"},
	} {
		_, press := ed(t, ragged[:2])
		walk(t, press, []step{s})
	}
}

// J joins the lines selected, or the line the cursor is on and the next, with
// one space for the break and the blanks around it, and none where either line
// is blank. The caret is on that space.
func TestJoin(t *testing.T) {
	lines := []string{"to be ", "  a by", "  ", "  by"}
	one := []string{"to be a by", "  ", "  by"}
	for _, s := range []step{
		{keys("J"), one, "", "normal +"},
		{keys("J", "d"), []string{"to bea by", "  ", "  by"}, "",
			"normal +"},
		{keys("x", "J"), one, "", "normal +"},
		{keys("x", "x", "J"), one, "", "normal +"},
		{keys("x", "x", "x", "J"), []string{"to be a by", "  by"}, "",
			"normal +"},
		{keys("j", "j", "J"), []string{"to be ", "  a by", "  by"},
			"", "normal +"},
		{keys("3", "J"), []string{"to be a by by"}, "", "normal +"},
		{keys("O", "ESC", "J"), lines, "", "normal +"},
	} {
		_, press := ed(t, lines)
		walk(t, press, []step{s})
	}
}

// A verb with a count asks once for its letter, and . gives it that again. An
// insert with one begins once.
func TestCountAsks(t *testing.T) {
	_, press := ed(t, ragged[:1])
	walk(t, press, []step{
		{keys("2", "f", "s", "d"), []string{"It ran short"}, "",
			"normal +"},
		{keys("2", "r", "X"), []string{"ItXran short"}, "",
			"normal +"},
		{keys("l", "."), []string{"ItXXan short"}, "", "normal +"},
		{keys("2", "o", "X"), []string{"ItXXan short", "X"}, "",
			"insert +"},
	})
}

// c leaves the space at the ends of what it changes, a word's or a line's
// indent, where d takes it. Space alone it changes.
func TestChangeLeavesSpace(t *testing.T) {
	for _, c := range []struct{ said, left string }{
		{"w c X", lines("  X be a", "  be by")},
		{"w w c X", lines("  to X a", "  be by")},
		{"e e c X", lines("  to X a", "  be by")},
		{"x c X", lines("  X", "  be by")},
		{"x x c X", "  X"},
		{"> 0 w c X", lines("Xto be a", "  be by")},
		{"w d", lines("  be a", "  be by")},
	} {
		_, press := ed(t, []string{"  to be a", "  be by"})
		press(keys("l", "l")...)
		got := lines(press(
			keys(strings.Fields(c.said)...)...).lines...)
		if got != c.left {
			t.Errorf("%s: %q, want %q", c.said, got, c.left)
		}
	}
}

// p over words leaves the space around them, as c does, unless what it puts
// there brings its own.
func TestPutLeavesSpace(t *testing.T) {
	for _, c := range []struct{ said, left string }{
		{"e y w w p", "to to a be by"},
		{"w y w w p", "to be to be by"},
		{"w y w p", "to to a be by"},
		{"e y $ b p", "to be a be to"},
		{"e y w w w w p", "to be a to by"},
	} {
		_, press := ed(t, []string{"to be a be by"})
		got := press(keys(strings.Fields(c.said)...)...).lines[0]
		if got != c.left {
			t.Errorf("%s: %q, want %q", c.said, got, c.left)
		}
	}
}

// i inserts before the selection and a after it, whichever end the cursor is.
func TestInsertAround(t *testing.T) {
	for _, s := range []step{
		{keys("$", "b", "i", "X"),
			[]string{"Its lines ran Xshort"}, "", "insert +"},
		{keys("$", "b", "a", "X"),
			[]string{"Its lines ran shortX"}, "", "insert +"},
	} {
		_, press := ed(t, ragged[:1])
		walk(t, press, []step{s})
	}
}

// What is put in place of whole lines is a line of its own, joined to neither
// the line above nor the one below; whole lines there add no blank one.
func TestPutOverLines(t *testing.T) {
	paste := tree.Key{Name: "PASTE", Text: "X"}
	x := []string{ragged[0], ragged[1], "X"}
	first := []string{"X", ragged[1], ragged[2]}
	for _, s := range []step{
		{keys("x", "c", "X"), first, "", "insert +"},
		{append(keys("x"), paste), first, "", "normal +"},
		{keys("x", "x", "c", "X"), []string{"X", ragged[2]}, "",
			"insert +"},
		{keys("x", "x", "c", "X", "ESC", "u"), ragged,
			text(ragged[:2]...),
			"normal 2 lines"},
		{keys("x", "y", "j", "x", "p"),
			[]string{ragged[0], ragged[0], ragged[2]}, "",
			"normal +"},
		{keys("G", "x", "c", "X"), x, "", "insert +"},
		{append(keys("G", "x"), paste), x, "", "normal +"},
		{keys("y", "G", "x", "p"),
			[]string{ragged[0], ragged[1], "I"}, "", "normal +"},
		{keys("x", "y", "G", "x", "p"),
			[]string{ragged[0], ragged[1], ragged[0]}, "",
			"normal +"},
	} {
		_, press := ed(t, ragged)
		walk(t, press, []step{s})
	}
}

// p leaves the cursor on the last line it put in, a blank one too, so p p
// puts the lines in twice, in their order. Over a blank line it takes its
// place.
func TestPutBlank(t *testing.T) {
	lines := []string{ragged[0], ""}
	for _, s := range []step{
		{keys("x", "x", "y", "p", "p"),
			slices.Concat(lines, lines, lines), "", "normal +"},
		{keys("x", "y", "j", "x", "p"),
			[]string{ragged[0], ragged[0]}, "", "normal +"},
	} {
		_, press := ed(t, lines)
		walk(t, press, []step{s})
	}
}

// A space that does not break is text, pasted or typed. A paste drops a
// control rune, and a count under way, for it goes in once.
func TestPasteText(t *testing.T) {
	_, press := ed(t, ragged[:1])
	in := []string{"3\u00a0cm" + ragged[0]}
	walk(t, press, []step{
		{append(keys("2"), tree.Key{Name: "PASTE",
			Text: "3\u00a0c\am"}), in, "", "normal +"},
		{keys("h"), in, "", "normal +"},
		{keys("d"), []string{"3\u00a0m" + ragged[0]}, "", "normal +"},
		{keys("r", "\u00a0"),
			[]string{"3\u00a0\u00a0" + ragged[0]}, "",
			"normal +"},
		{keys("i", "\u00a0"),
			[]string{"3\u00a0\u00a0\u00a0" + ragged[0]}, "",
			"insert +"},
	})
}

// * finds what is selected, a byte that is no UTF-8 too.
func TestSearchSelected(t *testing.T) {
	file := filepath.Join(t.TempDir(), noteFile)
	os.WriteFile(file, []byte(text("a\xff b\xff")), 0o644)
	press, _ := on(t, file)
	walk(t, press, []step{
		{keys("l", "*", "i", "X"), []string{"a\ufffd bX\ufffd"}, "",
			"insert +"},
	})
}

// * finds a word only whole, either way.
func TestSearchWord(t *testing.T) {
	for _, c := range []struct{ said, left string }{
		{"e * c X ESC", "to today a into X"},
		{"e * N c X ESC", "X today a into to"},
		{"$ b * N N c X ESC", "X today a into to"},
	} {
		_, press := ed(t, []string{"to today a into to"})
		got := press(keys(strings.Fields(c.said)...)...).lines[0]
		if got != c.left {
			t.Errorf("%s: %q, want %q", c.said, got, c.left)
		}
	}
}

// / finds a word inside another too, after * as well.
func TestSearchInside(t *testing.T) {
	_, press := ed(t, []string{"to today a into to"})
	to := tree.Key{Name: answer, Text: "to"}
	walk(t, press, []step{
		{append(keys("e", "*", "g", "/"), to, tree.Key{Name: "d"}),
			[]string{"to day a into to"}, "", "normal +"},
	})
}

// The letter f waits for is a key pressed: not the eye going or coming, a
// click, or a resize.
func TestFindWaits(t *testing.T) {
	_, press := ed(t, ragged[:1])
	walk(t, press, []step{
		{keys("f", "BLUR", "FOCUS", "RESIZE"), ragged[:1],
			"", "find:  normal"},
		{at("", ":1", 1), ragged[:1], "", "find:  normal"},
		{keys("s"), ragged[:1], "Its", "normal"},
	})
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
	line := text(ragged[0])
	walk(t, press, []step{
		{keys("x", "y"), ragged, "", "normal"},
		{keys("'"), ragged, line, "normal"},
		{keys("G"), ragged, "", "normal"},
		{keys("'"), ragged, line, "normal"},
		{keys("$", "w", "ESC", "'"), ragged, "t", "normal"},
	})
}

// m selects to the bracket or the quote that pairs with the one under the
// cursor, and on one that none pairs with the cursor stays where it is.
func TestMatch(t *testing.T) {
	for _, s := range []step{
		{keys("m"), []string{"(Its lines) ran short"}, "(Its lines)",
			"normal"},
		{keys("m"), []string{"(Its lines ran short"}, "", "normal"},
		{keys("m"), []string{"'Its lines' ran short"}, "'Its lines'",
			"normal"},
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
		{keys("x", "~"), []string{flipped}, text(flipped),
			"normal +"},
		{keys("."), ragged[:1], text(ragged[0]), "normal +"},
	})
}

// In extend, o trades the selection's ends.
func TestSwapEnds(t *testing.T) {
	for _, s := range []step{
		{keys("w", "w", "v", "h"), ragged[:1], "lines", "extend"},
		{keys("w", "w", "v", "o", "h"), ragged[:1], " lines ",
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
	paste := tree.Key{Name: "PASTE", Node: ":1", At: 30,
		Text: " by hand"}
	pasted := []string{ragged[0] + " by hand"}
	for _, s := range []step{
		{[]tree.Key{paste}, pasted, "", "normal +"},
		{append(keys("i"), paste), pasted, "", "insert +"},
	} {
		_, press := ed(t, ragged[:1])
		walk(t, press, []step{s})
	}
}

// > and < move a line by the file's own step: its fewest spaces, or a tab,
// which a file with no indent takes too. < takes what there is, up to a step.
func TestIndent(t *testing.T) {
	for _, c := range []struct {
		indent, said, left string
	}{
		{"    ", ">", "    to be"},
		{"    ", "> >", "        to be"},
		{"    ", "> > <", "    to be"},
		{"  ", ">", "  to be"},
		{TAB, ">", TAB + "to be"},
		{TAB, "> <", "to be"},
		{"", ">", TAB + "to be"},
	} {
		_, press := ed(t, []string{"to be", c.indent + "a be"})
		got := press(keys(strings.Fields(c.said)...)...).lines[0]
		if got != c.left {
			t.Errorf("%q, %s: %q, want %q", c.indent, c.said, got,
				c.left)
		}
	}
}

// A verb said in a message takes the lines it names, whole, and the text it is
// said with; one u takes it back, and . still says the person's own change.
func TestVerbs(t *testing.T) {
	_, press := ed(t, ragged)
	put := []string{"X", ragged[1], ragged[2]}
	walk(t, press, []step{
		{said("put", ":1", "X"), put, "", "normal +"},
		{said("undo", "", ""), ragged, text(ragged[0]), "normal"},
		{keys("g", "w", "d"), []string{"lines ran short", ragged[1],
			ragged[2]}, "", "normal +"},
		{said("pipe", ":2,3", "head -c1"), []string{"lines ran short",
			"f"}, text("f"), "normal +"},
		{keys("g", "."), []string{"ran short", "f"},
			"", "normal +"},
		{said("remove", ":2", ""), []string{"ran short"}, "",
			"normal +"},
		{said("remove", ":2", ""), []string{"ran short"}, "",
			"it ends at line 1  normal +"},
		{said("eat", "", ""), []string{"ran short"}, "",
			"no verb eat  normal +"},
		{said("undo", ":1", ""), []string{"ran short", "f"}, text("f"),
			"normal +"},
		// the text, and no line of it, is all of them
		{said("remove", ".", ""), []string{""}, "", "normal +"},
	})
}

// A key that could not do its act says why, and changes nothing.
func TestWhy(t *testing.T) {
	for _, s := range []step{
		{keys("p"), ragged, "", "nothing copied  normal"},
		{keys("G", "J"), ragged, "", "no line below  normal"},
		{append(keys(":"), tree.Key{Name: answer, Text: "three"}),
			ragged, "", "no line three  normal"},
	} {
		_, press := ed(t, ragged)
		walk(t, press, []step{s})
	}
}

// = refills the paragraph the caret is in and leaves its lines selected.
func TestReflow(t *testing.T) {
	_, press := ed(t, ragged)
	all := text(filled...)
	walk(t, press, []step{
		{keys("j", "="), filled, all, "normal + 3 lines"},
		{keys("="), filled, all,
			"filled already  normal + 3 lines"},
		{keys("u"), ragged, "", "normal"},
	})
}

// lint says how a note's lines would be in form, and with -f puts them so
// (`sh/lint`).
func TestLint(t *testing.T) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9")
	}
	sh, _ := filepath.Abs("../../../sh")
	t.Setenv("PATH", filepath.Dir(built)+":"+sh+":"+os.Getenv("PATH"))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("TMUX_PANE", "")
	note := filepath.Join(t.TempDir(), "note.md")
	joined := strings.Join(ragged, " ")
	os.WriteFile(note, []byte(text(ragged...)), 0o644)
	for _, c := range []struct{ typed, says, holds string }{
		{"lint note.md | sed 1,3d", text("-"+ragged[0], "-"+ragged[1],
			"-"+ragged[2], "+"+joined), text(ragged...)},
		{"lint -f note.md", "", text(joined)},
		{"lint note.md", "", text(joined)},
	} {
		run := exec.Command("bash", "-c", c.typed)
		run.Dir = filepath.Dir(note)
		says, _ := run.CombinedOutput()
		if string(says) != c.says || read(note) != c.holds {
			t.Errorf("%s: %q, and it holds %q; want %q, %q",
				c.typed, says, read(note), c.says, c.holds)
		}
	}
}

// | puts what a command prints in the place of what is selected, less the
// space around it, or with nothing selected of the cursor's line, and leaves
// it selected. A command that fails changes nothing, and ed says why.
func TestPipe(t *testing.T) {
	lower := "its lines ran short"
	for _, c := range []struct {
		selects, command string
		left             []string
		sel, foot        string
	}{
		{"x x", "tac", []string{ragged[1], ragged[0], ragged[2]},
			text(ragged[1], ragged[0]), "normal + 2 lines"},
		{"", "tr I i", []string{lower, ragged[1], ragged[2]},
			text(lower), "normal +"},
		{"w", "tr I i", []string{lower, ragged[1], ragged[2]},
			"its", "normal +"},
		{"$ b", "echo X", []string{"Its lines ran X", ragged[1],
			ragged[2]}, "X", "normal +"},
		{"x", "true", ragged[1:], "", "normal +"},
		{"", "cat", ragged, "", "no change  normal"},
		{"", "echo why >&2; false", ragged, "", "why  normal"},
		{"", "false", ragged, "", "false: exit status 1  normal"},
	} {
		_, press := ed(t, ragged)
		press(keys(strings.Fields(c.selects)...)...)
		walk(t, press, []step{
			{piped(c.command), c.left, c.sel, c.foot}})
	}
}

// One u undoes a |, and . says its command again and does not ask for it.
func TestPipeAgain(t *testing.T) {
	_, press := ed(t, ragged[:2])
	first, second := strings.ToUpper(ragged[0]), strings.ToUpper(ragged[1])
	one, both := []string{first, ragged[1]}, []string{first, second}
	walk(t, press, []step{
		{piped("tr a-z A-Z"), one, text(first), "normal +"},
		{keys("u"), ragged[:2], "", "normal"},
		{keys("."), one, text(first), "normal +"},
		{keys("j", "."), both, text(second), "normal +"},
	})
}

// In a program, = refills the text of a comment, after its mark, and never
// code.
func TestReflowComment(t *testing.T) {
	// the least of `lib/lang/test/testdata/ragged/view.go`
	program := []string{"package p", "",
		"// Reflow refills a paragraph, its lines", "// run short,",
		"// and keeps the lines its parts start on.",
		"func Reflow() {}"}
	refilled := []string{"package p", "",
		"// Reflow refills a paragraph, its lines run short, and" +
			" keeps the lines its",
		"// parts start on.", "func Reflow() {}"}
	file := filepath.Join(t.TempDir(), "p.go")
	os.WriteFile(file, []byte(text(program...)), 0o644)
	press, _ := on(t, file)
	comment := text(refilled[2:4]...)
	walk(t, press, []step{
		{keys("="), program, "", "nothing here to refill  normal"},
		{keys("j", "j", "="), refilled, comment,
			"normal + 2 lines"},
	})
}

// ] and [ walk these, ed going to each, but not while a change is unsaved.
func TestWalk(t *testing.T) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9")
	}
	home, dir := t.TempDir(), t.TempDir()
	sh, _ := filepath.Abs("../../../sh")
	these := ""
	for _, n := range []string{"one", "two"} {
		file := filepath.Join(dir, n)
		os.WriteFile(file, []byte(text(n)), 0o644)
		these += text(file)
	}
	at := filepath.Join(home, ".local/state/sys/these/none")
	os.MkdirAll(filepath.Dir(at), 0o755)
	os.WriteFile(at, []byte(these), 0o644)
	press, _ := on(t, "", "HOME="+home, "PATH="+sh+":"+os.Getenv("PATH"))
	one, two := []string{"one"}, []string{"two"}
	walk(t, press, []step{
		{keys("]"), one, "", "normal"},
		{keys("]"), two, "", "normal"},
		{keys("]"), two, "", "that was the last of these  normal"},
		{keys("d"), []string{"wo"}, "", "normal +"},
		{keys("["), []string{"wo"}, "",
			"unsaved: save first  normal +"},
		{keys("u", "["), one, "", "normal"},
		{keys("-"), two, "", "normal"},
		{keys("-"), one, "", "normal"},
	})
}

// With no file ed follows cur as fm's cursor moves: onto a file it edits, and
// onto a folder with no README it lets the file go for an empty buffer, rather
// than show the one the cursor left. Several lines it selects, whole. cur
// wakes it, no key pressed.
func TestChase(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, noteFile)
	os.WriteFile(file, []byte(text(ragged...)), 0o644)
	cur := filepath.Join(home, ".local/state/sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	os.WriteFile(cur, []byte(text(file)), 0o644)
	press, _ := on(t, "", "HOME="+home)
	for _, c := range []struct {
		cur   string
		lines []string
		sel   string
		foot  string
	}{
		{dir, []string{""}, "", "cur names nothing ed edits  normal"},
		{file, ragged, "", "normal"},
		{file + ":2,3", ragged,
			text(ragged[1:]...),
			"normal 2 lines"},
		{file + ":1", ragged, "", "normal"},
	} {
		os.WriteFile(cur, []byte(text(c.cur)), 0o644)
		got := press(keys(woken)...)
		want := shown{"text", c.lines, c.sel, c.foot, got.sent,
			got.copied}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %q, want %q", c.cur, got, want)
		}
	}
	// its file gone, the text stays, for cur names it still
	os.Remove(file)
	walk(t, press, []step{
		{at("", ":2", 1), ragged, "", "normal"},
		{keys("d"), []string{ragged[0], ragged[1][1:], ragged[2]}, "",
			"normal +"},
	})
}

// ed starts on the lines cur names, selected, as it goes to them.
func TestStart(t *testing.T) {
	home, file := t.TempDir(), filepath.Join(t.TempDir(), noteFile)
	os.WriteFile(file, []byte(text(ragged...)), 0o644)
	cur := filepath.Join(home, ".local/state/sys", "cur", "none")
	state.Write(cur, file+":2,3")
	press, _ := on(t, "", "HOME="+home)
	walk(t, press, []step{
		{nil, ragged, text(ragged[1:]...), "normal 2 lines"},
	})
}

// A file changed on disk is read again while ed holds nothing unsaved, and
// left alone while it does.
func TestReread(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(t.TempDir(), noteFile)
	write := func(line string) {
		os.WriteFile(file, []byte(text(line)), 0o644)
	}
	write("one")
	cur := filepath.Join(home, ".local/state/sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	os.WriteFile(cur, []byte(text(file)), 0o644)
	press, _ := on(t, "", "HOME="+home)
	press(keys("RESIZE")...)
	for _, c := range []struct{ disk, key, want string }{
		{"two", "RESIZE", "two"},
		{"two", "d", "wo"},
		{"three", "RESIZE", "wo"},
	} {
		write(c.disk)
		got := press(keys(c.key)...).lines
		if !reflect.DeepEqual(got, []string{c.want}) {
			t.Errorf("%s, %s: %q, want %q", c.disk, c.key, got,
				c.want)
		}
	}
}

// Down a pipe a key sends the lines it changed and no other, however long the
// text is.
func TestSent(t *testing.T) {
	_, press := ed(t, ragged)
	for _, c := range []struct {
		key  string
		sent []string
	}{
		{"j", ragged[:2]}, // the line left, and the one it is on
		{"O", []string{"", ragged[1]}},
		{"X", []string{"X"}},
		{"ESC", []string{"X"}},
		{"ESC", nil},
		{"u", ragged[1:2]},
	} {
		got := press(keys(c.key)...).sent
		if !slices.Equal(got, c.sent) {
			t.Errorf("%s: sent %q, want %q", c.key, got, c.sent)
		}
	}
}

// eds is a home where more than one ed is on the desk, their environment
// there, with a take that keeps all it is given in the folder took, and what
// is unsaved or taken: the file of each text, and the text.
func eds(t *testing.T) (env []string, there func(kind string) string) {
	home, bin := t.TempDir(), t.TempDir()
	os.Mkdir(filepath.Join(home, "took"), 0o755)
	os.WriteFile(filepath.Join(bin, "take"),
		[]byte(text("#!/bin/sh", `mv "$1" "$HOME/took"`)), 0o755)
	return []string{"HOME=" + home, "FR=view/edit",
			"PATH=" + bin + ":" + os.Getenv("PATH")},
		func(kind string) (all string) {
			in := filepath.Join(home, "took")
			if kind == "unsaved" {
				in = unsaved(home, "")
			}
			texts, _ := os.ReadDir(in)
			for _, f := range texts {
				p := f.Name()
				all += p[strings.LastIndex(p, `\`)+1:] + ": " +
					read(filepath.Join(in, p))
			}
			return all
		}
}

// unsaved is where the text of a file is that ed holds unsaved: by its path,
// each / a \.
func unsaved(home, file string) string {
	return filepath.Join(home, ".local/state/sys/unsaved/none",
		strings.ReplaceAll(file, "/", `\`))
}

// On a desk the text of ed's file is there, for the lens and for fm's q, from
// an edit until a save. What an ed that was killed left of that file goes to
// gone.
func TestUnsaved(t *testing.T) {
	env, there := eds(t)
	home := strings.TrimPrefix(env[0], "HOME=")
	file := filepath.Join(t.TempDir(), noteFile)
	os.WriteFile(file, []byte(text(ragged[0])), 0o644)
	os.MkdirAll(unsaved(home, ""), 0o755)
	os.WriteFile(unsaved(home, file), []byte(text("left")), 0o644)
	press, _ := on(t, file, env...)
	for _, c := range []struct{ key, foot, held string }{
		{"d", "normal +", "note: " + text("ts lines ran short")},
		{"d", "normal +", "note: " + text("s lines ran short")},
		{"s", "wrote " + file + "  normal", ""},
		{"d", "normal +", "note: " + text(" lines ran short")},
	} {
		foot := press(keys(c.key)...).foot
		if held := there("unsaved"); foot != c.foot || held != c.held {
			t.Errorf("%s: %q %q, want %q %q", c.key, foot, held,
				c.foot, c.held)
		}
	}
	if got, want := there("took"), "note: "+text("left"); got != want {
		t.Errorf("take got %q, want %q", got, want)
	}
}

// Each ed on a desk holds its own text there, so a save of one leaves the
// other's, and an ed that is on no desk holds none. A hang-up, as the desk's
// end gives them, hands what each holds to take, which puts it in gone, and it
// is no more unsaved.
func TestTwo(t *testing.T) {
	env, there := eds(t)
	dir := t.TempDir()
	var presses []press
	var runs []*exec.Cmd
	for _, name := range []string{"keys", "mouse", "saved", "alone"} {
		file := filepath.Join(dir, name)
		os.WriteFile(file, []byte(text(ragged[0])), 0o644)
		if name == "alone" {
			env = append(env, "FR=")
		}
		p, c := on(t, file, env...)
		p(keys("d")...)
		presses, runs = append(presses, p), append(runs, c)
	}
	presses[2](keys("s")...)
	held := "keys: " + text("ts lines ran short") + "mouse: " +
		text("ts lines ran short")
	if got := there("unsaved"); got != held {
		t.Fatalf("unsaved are %q, want %q", got, held)
	}
	for _, c := range runs {
		c.Process.Signal(syscall.SIGHUP)
	}
	for _, c := range runs {
		c.Wait()
	}
	if u, got := there("unsaved"), there("took"); u != "" || got != held {
		t.Errorf("hung up: unsaved %q, taken %q, want %q", u, got,
			held)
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
		note := filepath.Join(dir, noteFile)
		other := filepath.Join(dir, "other")
		os.WriteFile(note, []byte(text(ragged[0])), perm)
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
		holds, want := strings.Join(names, " "), text("X"+ragged[0])
		inPlace, mode := os.SameFile(was, now), now.Mode().Perm()
		if inPlace != c.inPlace || holds != c.holds || mode != perm ||
			read(note) != want || read(other) != want {
			t.Errorf("%t %q %v %q %q, want %t %q %v %q", inPlace,
				holds, mode, read(note), read(other),
				c.inPlace, c.holds, perm, want)
		}
	}
}

// A save writes back the bytes it was not asked to change, those that are no
// UTF-8 among them, and = fills a line around one.
func TestSaveBytes(t *testing.T) {
	for _, c := range []struct {
		was  string
		keys []tree.Key
		want string
	}{
		{text("Its\xe9 lines"), keys("d", "s"), text("ts\xe9 lines")},
		{text("Its\xe9", "lines"), keys("=", "s"),
			text("Its\xe9 lines")},
	} {
		file := filepath.Join(t.TempDir(), noteFile)
		os.WriteFile(file, []byte(c.was), 0o644)
		press, _ := on(t, file)
		press(c.keys...)
		if got := read(file); got != c.want {
			t.Errorf("%q: %q, want %q", c.was, got, c.want)
		}
	}
}

// A file ed may not write says so in the foot, before you type.
func TestReadOnly(t *testing.T) {
	file := filepath.Join(t.TempDir(), noteFile)
	os.WriteFile(file, []byte(text(ragged[0])), 0o444)
	press, _ := on(t, file)
	walk(t, press, []step{
		{keys("l"), ragged[:1], "", "normal read-only"},
	})
}

// What another program puts in the text ed shares while it is unsaved, ed
// takes as one change: u brings its own text back, and the disk is left alone.
// It hears of it as cur is said, as p says it, though it was given its file.
func TestHear(t *testing.T) {
	home := t.TempDir()
	file, press := ed(t, ragged[:1], "HOME="+home, "FR=ed")
	shared := unsaved(home, file)
	mine := []string{"ts lines ran short"}
	put := []string{ragged[0], ragged[2]}
	walk(t, press, []step{{keys("d"), mine, "", "normal +"}})
	os.WriteFile(shared, []byte(text(put...)), 0o644)
	state := filepath.Join(home, ".local/state/sys")
	os.WriteFile(filepath.Join(state, "cur", "none"), []byte(text(file)),
		0o644)
	walk(t, press, []step{
		{keys(woken), put, "", "normal +"},
		{keys("RESIZE"), put, "", "normal +"},
		{keys("u"), mine, "", "normal +"},
		{keys("u"), ragged[:1], "", "normal"},
	})
	if got := read(file); got != text(ragged[0]) {
		t.Errorf("the disk holds %q", got)
	}
}

// A save leaves a file it may not write, or cannot read to see whether it
// has changed, and the text stays unsaved.
func TestSaveRefused(t *testing.T) {
	for _, mode := range []fs.FileMode{0o444, 0o200} {
		file, press := ed(t, ragged[:1])
		os.Chmod(file, mode)
		foot := press(keys("d", "s")...).foot
		want := "save failed: open " + file +
			": permission denied  normal +"
		os.Chmod(file, 0o644)
		if got := read(file); foot != want || got != text(ragged[0]) {
			t.Errorf("%v: %q %q, want %q %q", mode, foot, got,
				want, text(ragged[0]))
		}
	}
}

// A left click and a save move cur to their line only while cur is ed's file:
// a file a program hands ed, as git does its commit message, leaves cur where
// it was. ed given no file, which follows cur, says a click alone.
func TestSayCur(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, noteFile)
	os.WriteFile(file, []byte(text(ragged...)), 0o644)
	cur := filepath.Join(home, ".local/state/sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	click, save := at("", ":2", 0), keys("j", "s")
	for _, c := range []struct {
		name, file string // no file: ed follows cur
		do         []tree.Key
		was, want  string
	}{
		{"click", file, click, file, file + ":2"},
		{"click", file, click, dir, dir},
		{"save", file, save, file, file + ":2"},
		{"save", file, save, dir, dir},
		{"click, -f", "", click, file, file + ":2"},
		{"save, -f", "", save, file, file},
	} {
		os.WriteFile(cur, []byte(text(c.was)), 0o644)
		press, _ := on(t, c.file, "HOME="+home)
		press(c.do...)
		if got := strings.TrimSpace(read(cur)); got != c.want {
			t.Errorf("%s, cur %s: %q, want %q", c.name, c.was, got,
				c.want)
		}
	}
}

// What the mouse selected is told to the view for X's primary selection, once
// its button is let go, and what y takes for the clipboard. A click selects
// nothing, and tells nothing.
func TestCopies(t *testing.T) {
	_, press := ed(t, ragged[:1])
	for _, c := range []struct {
		what      string
		do        []tree.Key
		sel, text string
	}{
		{"a click", at("", ":1", 5), "", ""},
		{"let go", keys("MOUSEUP"), "", ""},
		{"a drag over lines", at("DRAG", ":1", 9), "", ""},
		{"let go", keys("MOUSEUP"), "primary", "lines"},
		{"y", keys("y"), "clipboard", "lines"},
		{"a double click on ran", at("DOUBLE", ":1", 11), "", ""},
		{"let go", keys("MOUSEUP"), "primary", "ran"},
	} {
		want := tree.Clip{Sel: c.sel, Text: c.text}
		if got := press(c.do...).copied; got != want {
			t.Errorf("%s: %+v, want %+v", c.what, got, want)
		}
	}
}

// q ends ed, asking first of work unsaved, which an edit undone is not, and
// where any key but y keeps it.
func TestQuit(t *testing.T) {
	d, asks := []string{"ts lines ran short"}, "discard the changes? "
	_, press := ed(t, ragged[:1])
	walk(t, press, []step{{keys("d", "u", "q"), ragged[:1], "", ended}})
	_, press = ed(t, ragged[:1])
	walk(t, press, []step{
		{keys("d"), d, "", "normal +"},
		{keys("q"), d, "", asks},
		{keys("q"), d, "", "normal +"},
		{keys("q"), d, "", asks},
		{keys("y"), d, "", ended},
	})
}

// On a desk, Tab runs fr show - and q fr go fm, from ed's name there, and type
// nothing; q asks first of work unsaved, which stays, and ends an ed that has
// none where the desk has no fm. Off a desk Tab has nothing to show.
func TestTurn(t *testing.T) {
	bin, ran := t.TempDir(), filepath.Join(t.TempDir(), "ran")
	os.WriteFile(filepath.Join(bin, "fr"), []byte(text("#!/bin/sh",
		`echo "$FR $*" >`+ran, `test "$FR" != nofm`)), 0o755)
	path := "PATH=" + bin + ":" + os.Getenv("PATH")
	const cut = "ts lines ran short"
	for _, c := range []struct{ name, keys, line, foot, told string }{
		{"view/edit", "TAB", ragged[0], "normal",
			text("view/edit show -")},
		{"", "TAB", ragged[0], "only on a desk  normal", ""},
		{"view/edit", "q", ragged[0], "normal",
			text("view/edit go fm")},
		{"view/edit", "d q", cut, "leave it unsaved? ", ""},
		{"view/edit", "d q n", cut, "normal +", ""},
		{"view/edit", "d q y", cut, "normal +",
			text("view/edit go fm")},
		{"nofm", "d q y", cut, "normal +", text("nofm go fm")},
		{"nofm", "q", ragged[0], ended, text("nofm go fm")},
	} {
		os.Remove(ran)
		_, press := ed(t, ragged[:1], path, "FR="+c.name)
		got := press(keys(strings.Fields(c.keys)...)...)
		want := shown{"text", []string{c.line}, "", c.foot, got.sent,
			got.copied}
		settled(func() bool { return read(ran) == c.told })
		if !reflect.DeepEqual(got, want) || read(ran) != c.told {
			t.Errorf("%q %s: %q, fr told %q; want %q, %q", c.name,
				c.keys, got, read(ran), want, c.told)
		}
	}
}

// Enter sends the terminal the selection, or the cursor's line and what is
// indented under it, as it stands, unsaved too, and goes on to the next line
// that has text.
func TestSend(t *testing.T) {
	bin, ran := t.TempDir(), filepath.Join(t.TempDir(), "ran")
	os.WriteFile(filepath.Join(bin, "fr"),
		[]byte(text("#!/bin/sh", `printf '%s|' "$@" >`+ran)), 0o755)
	path := "PATH=" + bin + ":" + os.Getenv("PATH")
	held := []string{"sum(a)", "", "def add(a, b):", "    return a + b",
		"add(3, 4)"}
	for _, c := range []struct{ keys, sent, next string }{
		{"ENTER", text("sum(a)"), "def"},
		{"j j ENTER", text("def add(a, b):", "    return a + b"),
			"add"},
		{"j j x ENTER", text("def add(a, b):"), "    return"},
		{"w ENTER", "sum", "def"},
		{"3 w ENTER", "a", "def"},
		{"d ENTER", text("um(a)"), "def"},
		{"j ENTER", "", "def"},
		{"G ENTER", text("add(3, 4)"), "add"},
	} {
		os.Remove(ran)
		_, press := ed(t, held, path, "FR=view/edit")
		press(keys(strings.Fields(c.keys)...)...)
		want := ""
		if c.sent != "" {
			want = "hand|" + c.sent + "|"
		}
		if got := read(ran); got != want {
			t.Errorf("%s: sent %q, want %q", c.keys, got, want)
		}
		if got := press(keys("e")...).sel; got != c.next {
			t.Errorf("%s: on to %q, want %q", c.keys, got, c.next)
		}
	}
}

// What is selected in an ed that follows cur is cur's lines, and let go, the
// cursor's line; a move alone says nothing. What cur is told to be meanwhile
// stays, and what enter sent is this.
func TestMean(t *testing.T) {
	home := t.TempDir()
	file := filepath.Join(t.TempDir(), noteFile)
	os.WriteFile(file, []byte(text(ragged...)), 0o644)
	cur := filepath.Join(home, ".local/state/sys", "cur", "none")
	os.MkdirAll(filepath.Dir(cur), 0o755)
	os.WriteFile(cur, []byte(text(file)), 0o644)
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "fr"), []byte(text("#!/bin/sh")),
		0o755)
	press, _ := on(t, "", "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	for _, c := range []struct{ said, key, want string }{
		{"", "j", ""},
		{"", "$", ""},
		{"", "w", ":2"},
		{"", "x", ":2"},
		{"", "x", ":2,3"},
		{"", " ", ":3"},
		{"", "k", ":3"},
		{"", "x", ":2"},
		{file, "RESIZE", ""},
		{"", "ENTER", ":2"},
		{"", "ENTER", ":3"},
		{"", "RESIZE", ":3"},
	} {
		if c.said != "" {
			os.WriteFile(cur, []byte(text(c.said)), 0o644)
		}
		press(keys(c.key)...)
		got := strings.TrimPrefix(strings.TrimSpace(read(cur)), file)
		if got != c.want {
			t.Errorf("%q: %q, want %q", c.key, got, c.want)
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

// onTerm runs ed on a file of the home holding lines, on st's terminal as vt
// keeps it, cols by high, and does each act there in turn: st sends ed what a
// person types or presses, and the check reads as many lines of the screen as
// the file has.
func onTerm(t *testing.T, cols, high int, lines []string, acts []act) {
	home := t.TempDir()
	file := filepath.Join(home, noteFile)
	os.WriteFile(file, []byte(text(lines...)), 0o644)
	c := exec.Command(built, file)
	c.Env = append(os.Environ(), "HOME="+home, "TMUX_PANE=", "FR=",
		"DISPLAY=")
	pty, err := vt.Start(c, cols, high)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Process.Kill(); pty.Close(); c.Wait() })
	var mu sync.Mutex
	screen := vt.New(cols, high, pty)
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
	onTerm(t, cols, high, []string{wide}, []act{
		{"end", key(vt.End, 0),
			[]string{" " + strings.Repeat("😀", 48) + "end"}},
	})
}

// A control rune shows as ?, for the terminal would act on it: a line of a
// file from DOS ends in one. An accent takes no column, so a click on the b
// after one falls on the b.
func TestTermShown(t *testing.T) {
	lines := []string{"Its" + CR, "\x1b[2Jran", "a\u0301b"}
	onTerm(t, cols, high, lines, []act{
		{"drawn", types(""), []string{" Its?", " ?[2Jran", " ab"}},
		{"a click on b, r and X", func(st *vt.Term) {
			st.Press(1, 2, 2, 0)
			st.Release(1, 2, 2, 0)
			types("rX")(st)
		}, []string{" Its?", " ?[2Jran", " aX"}},
	})
}

// A right click hands its word to click, and is a left one too, so the caret
// goes there; in the selection, which it is of, the caret stays.
func TestTermRight(t *testing.T) {
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "click"),
		[]byte(text("#!/bin/sh")), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	right := func(x int, then string) func(*vt.Term) {
		return func(st *vt.Term) {
			st.Press(3, x, 0, 0)
			st.Release(3, x, 0, 0)
			types(then)(st)
		}
	}
	onTerm(t, 24, 2, ragged[:2], []act{
		{"drawn", types(""), []string{" Its lines ran short",
			" normal  ~/" + noteFile + " 1:1 50%"}},
		{"on lines", right(5, ""), []string{" Its lines ran short",
			" normal  ~/" + noteFile + " 1:5 50%"}},
		{"e, to its end", types("e"), []string{" Its lines ran short",
			" normal  ~/" + noteFile + " 1:9 50%"}},
		{"in it, and d", right(7, "d"), []string{" Its  ran short",
			" normal  ~/" + noteFile + " 1:5 50%"}},
	})
}

// Presses on one cell are a double click and then a triple one, and a move
// after the first of them is a hand that is not still, where one after a
// single press is a drag.
func TestTermClicks(t *testing.T) {
	// clicks is n presses on cell x, the last let go on cell to
	clicks := func(n, x, to int, then string) func(*vt.Term) {
		return func(st *vt.Term) {
			for i := range n {
				st.Press(1, x, 0, 0)
				if i == n-1 {
					st.Move(to, 0, 0)
				}
				st.Release(1, x, 0, 0)
			}
			types(then)(st)
		}
	}
	onTerm(t, 30, 2, ragged[:2], []act{
		{"drawn", types(""), []string{" Its lines ran short",
			" normal  ~/" + noteFile + " edit  1:1 50%"}},
		{"two on lines, and d", clicks(2, 6, 7, "d"),
			[]string{" Its  ran short",
				" normal  ~/" + noteFile + " +     1:5 50%"}},
		{"one, to the t of Its, and d", clicks(1, 1, 2, "d"),
			[]string{" s  ran short",
				" normal  ~/" + noteFile + " +     1:1 50%"}},
		{"three, and d", clicks(3, 8, 9, "d"),
			[]string{" for they were wrapped by hand",
				" normal  ~/" + noteFile + " +    1:1 100%"}},
	})
}

// On a terminal too narrow for it the status line is cut, since a last row
// too wide would scroll the lines away, and on one too short for a page pgdn
// still goes a line on.
func TestTermSmall(t *testing.T) {
	lines := []string{"Its", "ran"}
	onTerm(t, 12, 2, lines, []act{
		{"drawn", types(""), []string{" Its", " normal  ~/"}},
		{"pgdn", key(vt.PageDown, 0), []string{" ran", " normal  ~/"}},
		{"a search wider than the pane", types("/the lines ran"),
			[]string{" ran", "e lines ran"}},
	})
}

// Where they do not all fit, ed's name goes from the status line first.
func TestTermNarrow(t *testing.T) {
	onTerm(t, 24, 2, []string{"Its", "ran"}, []act{
		{"drawn", types(""),
			[]string{" Its",
				" normal  ~/" + noteFile + " 1:1 50%"}},
	})
}

// ed's status line ends in its name, the cursor's line and column, and how far
// down the text that line is, and gives way to what ed asks. The file is as
// many lines as the terminal has rows, one more than the body shows, so the
// check reads the status line too.
func TestTermStatus(t *testing.T) {
	lines := slices.Concat(ragged, ragged, ragged[:2])
	end := withStatus(lines[1:], "8:1 100%")
	onTerm(t, cols, high, lines, []act{
		{"drawn", types(""), withStatus(lines[:high-1], "1:1 12%")},
		{"G", types("G"), end},
		{"q, the text edited, though it reads the same", types("$~q"),
			append(end[:high-1:high-1],
				"discard the changes?")},
	})
}

// withStatus is body lines in ed's gutter above its status line, with at at
// the right.
func withStatus(body []string, at string) []string {
	var rows []string
	for _, l := range body {
		rows = append(rows, " "+l)
	}
	left := " normal  ~/" + noteFile
	at = "edit  " + at
	room := cols - 1 - len(left) - len(at)
	return append(rows, left+strings.Repeat(" ", room)+at)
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
	onTerm(t, cols, high, ragged[:1], []act{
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

// lines is a text of these rows, one a line, without a last newline.
func lines(rows ...string) string { return strings.Join(rows, NL) }

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }
