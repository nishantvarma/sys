package test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"sys/outline"
)

// drawn is one draw of the lens's, as its view hears it.
type drawn struct {
	Tree   outline.Node
	Status string
	State  []string
}

// rows is a drawing's rows, each its text.
func (d drawn) rows() string {
	var out []string
	for _, k := range d.Tree.Kids {
		out = append(out, k.Text)
	}
	return strings.Join(out, "|")
}

// find is the first part of a drawing, its parts and theirs, that ok
// takes; nil for none.
func (d drawn) find(ok func(*outline.Node) bool) *outline.Node {
	var walk func(ns []*outline.Node) *outline.Node
	walk = func(ns []*outline.Node) *outline.Node {
		for _, n := range ns {
			if ok(n) {
				return n
			}
			if f := walk(n.Kids); f != nil {
				return f
			}
		}
		return nil
	}
	return walk(d.Tree.Kids)
}

// lensOn is studio show, args after it, at the end of a pipe in dir, as a
// host runs it, with home its home and no tmux to reach: a way to press a
// key, and until, the first draw ok takes (waits); ended is closed as the
// lens ends.
func lensOn(t *testing.T, home, dir string, args ...string) (
	press func(outline.Key), until func(string, func(drawn) bool) drawn,
	ended <-chan struct{}) {
	press, draws, ended := lensDraws(t, home, dir, args...)
	until = func(why string, ok func(d drawn) bool) drawn {
		t.Helper()
		return waits(t, draws, ended, why, ok)
	}
	return press, until, ended
}

// waits is the first of draws that ok takes within a few seconds, which
// fails the test, saying why, when none does or the lens ends first.
func waits(t *testing.T, draws <-chan drawn, ended <-chan struct{},
	why string, ok func(drawn) bool) drawn {
	t.Helper()
	var last drawn
	end := time.After(5 * time.Second)
	for {
		select {
		case d := <-draws:
			if last = d; ok(d) {
				return d
			}
		case <-ended:
			t.Fatalf("%s: the lens ended", why)
		case <-end:
			t.Fatalf("%s: last drew %q %v %q", why, last.Tree.Kind,
				last.State, last.rows())
		}
	}
}

// quiet is how many of draws come until none has for half a second.
func quiet(draws <-chan drawn) int {
	for n := 0; ; n++ {
		select {
		case <-draws:
		case <-time.After(500 * time.Millisecond):
			return n
		}
	}
}

// marked is whether the cursor is on a part, for find.
func marked(k *outline.Node) bool { return k.Cur }

// put writes the window none's state of a kind under home, cur, unsaved
// or text, whole, as a program writes it; said reads it.
func put(home, kind, s string) {
	p := filepath.Join(home, ".config", "sys", kind, "none")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p+".new", []byte(s), 0o644)
	os.Rename(p+".new", p)
}

func said(home, kind string) string {
	p := filepath.Join(home, ".config", "sys", kind, "none")
	b, _ := os.ReadFile(p)
	return strings.TrimSpace(string(b))
}

// lensDraws is studio show, as lensOn runs it: a way to press a key, and
// each draw as it comes; ended is closed as the lens ends.
func lensDraws(t *testing.T, home, dir string, args ...string) (
	press func(outline.Key), draws <-chan drawn, ended <-chan struct{}) {
	c := exec.Command(built(t), append([]string{"show"}, args...)...)
	c.Env = append(os.Environ(), "HOME="+home, "TMUX=", "TMUX_PANE=",
		"STUDIO=")
	c.Dir = dir
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); c.Process.Kill(); c.Wait() })
	ds, end := make(chan drawn, 64), make(chan struct{})
	go func() {
		defer close(end)
		dec := json.NewDecoder(out)
		for {
			var m struct{ Draw *drawn }
			if dec.Decode(&m) != nil {
				return
			}
			if m.Draw != nil {
				ds <- *m.Draw
			}
		}
	}()
	enc := json.NewEncoder(in)
	press = func(k outline.Key) {
		enc.Encode(map[string]outline.Key{"key": k})
	}
	return press, ds, end
}

// shows is whether a draw shows the lens named, first in its state.
func shows(lens string) func(d drawn) bool {
	return func(d drawn) bool {
		return len(d.State) > 0 && d.State[0] == lens
	}
}

// note is a note in dir that draws as a picture: two lanes, a box in
// each, and a message between them; and its parts as the outline shows
// them at its top, its title, run on as a paragraph does, and the
// sections under it (`outline/parts.go:/func Parts/`).
const note = "t\nup\n  a\n    → b  go\nlow\n  b\n"
const noted = "t up|a|low"

// TestLens: given no lens, studio show shows every way: the note cur names
// as its outline, a tree of its parts, the lens shown in its state, the
// cursor on the part cur's line is in. While ed holds the note unsaved it
// shows the text ed holds, and the file again once ed lets it go. Tab turns to
// the render, the note's items as they nest for its picture, and again to
// the diff; git reads the file as saved, and the diff says so while ed
// holds the note. A key on a row, once the pane has the eye, says the row
// to cur; and q, outside a frame, ends it.
func TestLens(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, "note")
	os.WriteFile(file, []byte(note), 0o644)
	put(home, "cur", file+":4\n")
	press, until, ended := lensOn(t, home, dir, "-s")

	d := until("no outline", shows("outline"))
	if d.Tree.Kind != "outline" || d.rows() != noted {
		t.Fatalf("the outline: %q %q", d.Tree.Kind, d.rows())
	}
	if c := d.find(marked); c == nil || c.ID != outline.At(file, 4) {
		t.Errorf("the cursor is on %v, not on cur's line, 4", c)
	}
	put(home, "text", note+"  c\n")
	put(home, "unsaved", file+"\n")
	d = until("no text as ed holds it", func(d drawn) bool {
		return d.find(func(k *outline.Node) bool {
			return k.Text == "b c"
		}) != nil
	})
	if !strings.Contains(d.Status, "unsaved") {
		t.Errorf("ed's text, and the word is %q", d.Status)
	}
	os.Remove(filepath.Join(home, ".config", "sys", "unsaved", "none"))
	until("ed let go, and the file is not shown", func(d drawn) bool {
		return d.rows() == noted
	})
	press(outline.Key{Name: "TAB"})
	d = until("Tab showed no render", shows("render"))
	if d.Tree.Kind != "picture" || d.rows() != "t|up|low" {
		t.Errorf("the render: %q %q", d.Tree.Kind, d.rows())
	}
	press(outline.Key{Name: "TAB"})
	d = until("Tab again showed no diff", shows("diff"))
	if len(d.Tree.Kids) != 1 || d.Tree.Kids[0].Kind != "waits" {
		t.Errorf("a diff outside git says no why: %q", d.rows())
	}
	put(home, "unsaved", file+"\n")
	saved := func(d drawn) bool {
		return strings.HasSuffix(d.Status, "of the file as saved")
	}
	until("the diff, ed holding the note, says nothing of it", saved)
	os.Remove(filepath.Join(home, ".config", "sys", "unsaved", "none"))
	press(outline.Key{Name: "TAB"})
	until("Tab from the last lens is not the first", shows("outline"))
	press(outline.Key{Name: "FOCUS"})
	press(outline.Key{Node: outline.At(file, 5)})
	until("a key on a row", func(drawn) bool {
		return said(home, "cur") == outline.At(file, 5)
	})
	press(outline.Key{Name: "q"})
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("q outside a frame did not end the lens")
	}
}

// TestLensOne: given a lens, studio show shows that one alone, as a tab
// of a frame's lens view does: Tab is the frame's, so outside a frame it
// says why and shows the same lens.
func TestLensOne(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, "note")
	os.WriteFile(file, []byte(note), 0o644)
	put(home, "cur", file+"\n")
	press, until, _ := lensOn(t, home, dir, "render", "-s")
	d := until("no render", shows("render"))
	if d.Tree.Kind != "picture" {
		t.Fatalf("the render alone: %q", d.Tree.Kind)
	}
	press(outline.Key{Name: "TAB"})
	d = until("Tab outside a frame said nothing", func(d drawn) bool {
		return d.Status != "" && !strings.HasPrefix(d.Status, "what")
	})
	if !shows("render")(d) {
		t.Errorf("Tab outside a frame turned the lens: %v", d.State)
	}
}

// TestLensKinds: the lens reads each thing by the reader for its kind
// (`studio/4-lens/26-readers.go`): a Go file by its declarations, which
// render as a doc; a Python file by its defs, by page/py, a program, a
// doc too; a note with no message, a doc too; a script by its indent, a
// line a part, which has no render but its source, and says so.
func TestLensKinds(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	files := map[string]string{
		"f.go":   "package f\n\n// F is one.\nfunc F() {}\n",
		"m.py":   "def f():\n    pass\n",
		"note":   "a note\n\nprose, and no message\n",
		"script": "#!/bin/sh\necho hi\n",
	}
	for name, text := range files {
		os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644)
	}
	kinds := func(d drawn) string {
		var out []string
		for _, k := range d.Tree.Kids {
			out = append(out, k.Kind)
		}
		return strings.Join(out, " ")
	}
	for _, c := range []struct{ file, parts, render string }{
		{"f.go", "title func", "doc"},
		{"m.py", "func", "doc"},
		{"note", "title para", "doc"},
		{"script", "line line", "waits"},
	} {
		put(home, "cur", filepath.Join(dir, c.file)+"\n")
		_, until, _ := lensOn(t, home, dir, "outline", "-s")
		d := until(c.file+": no outline", shows("outline"))
		if d.Tree.Kind != "outline" || kinds(d) != c.parts {
			t.Errorf("%s: the outline is %q, its parts %q, not %q",
				c.file, d.Tree.Kind, kinds(d), c.parts)
		}
		_, until, _ = lensOn(t, home, dir, "render", "-s")
		d = until(c.file+": no render", shows("render"))
		got := d.Tree.Kind // a render that says why is no kind, a why
		if got == "" {
			got = kinds(d)
		}
		if got != c.render {
			t.Errorf("%s: the render is %q, not %q", c.file, got,
				c.render)
		}
	}
}

// TestLensPython: Python's reader, page/py -t, gives each part the line
// it starts on, as its id, a docstring's every paragraph too, so that no
// two parts share one and the cursor lights the one it is on; a def's
// name is a run of its text, not a part under it; and a class holds its
// fields, each a value, its name a run, and its defs, in the order
// written.
func TestLensPython(t *testing.T) {
	src := `"""Title.

Two.

Three,
run on.

Four.
"""


def f():
    pass


class T:
    x = 1

    def m(self):
        pass
`
	c := exec.Command("../../medium/page/py", "-t", "m.py")
	c.Stdin = strings.NewReader(src)
	out, err := c.Output()
	if err != nil {
		t.Fatal(err)
	}
	var parts []*outline.Node
	if err := json.Unmarshal(out, &parts); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, p := range parts {
		ids = append(ids, p.ID)
	}
	want := "m.py:1 m.py:3 m.py:5 m.py:8 m.py:12 m.py:16"
	if got := strings.Join(ids, " "); got != want {
		t.Errorf("the parts start at %s, not %s", got, want)
	}
	f, T := parts[4], parts[5]
	if len(f.Runs) != 3 || f.Runs[1].Kind != "name" ||
		f.Runs[1].Text != "f" || len(f.Kids) != 0 {
		t.Errorf("def f(): runs %v, parts %v", f.Runs, f.Kids)
	}
	if len(T.Kids) != 2 {
		t.Fatalf("class T holds %d parts, not x and m", len(T.Kids))
	}
	x, m := T.Kids[0], T.Kids[1]
	if x.ID != "m.py:17" || x.Kind != "value" || x.Text != "x = 1" ||
		x.Runs[0].Kind != "name" || x.Runs[0].Text != "x" ||
		m.ID != "m.py:19" || m.Kind != "func" {
		t.Errorf("class T: %+v, %+v", *x, *m)
	}
}

// TestLensGo: Go's reader puts a method under its type, out of the order
// the file has them, and the cursor still goes to the part ed's line is
// in, the method; and a file half typed shows as far as it parses, the
// word saying where it stopped.
func TestLensGo(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	m := filepath.Join(dir, "m.go")
	os.WriteFile(m, []byte("package m\n\ntype T struct{}\n\n"+
		"func F() {}\n\nfunc (T) M() {\n\treturn\n}\n"), 0o644)
	b := filepath.Join(dir, "b.go")
	os.WriteFile(b, []byte("package b\n\nfunc F() {\n"), 0o644)
	put(home, "cur", m+":8\n")
	_, until, _ := lensOn(t, home, dir, "outline", "-s")
	d := until("no outline of m.go", shows("outline"))
	if c := d.find(marked); c == nil || c.ID != outline.At(m, 7) {
		t.Errorf("the cursor is on %v, not on M, line 7", c)
	}
	put(home, "cur", b+"\n")
	_, until, _ = lensOn(t, home, dir, "outline", "-s")
	d = until("no outline of b.go", shows("outline"))
	if len(d.Tree.Kids) != 2 || !strings.Contains(d.Status, "b.go:3:") {
		t.Errorf("a file half typed: %d parts, the word %q",
			len(d.Tree.Kids), d.Status)
	}
}

// gate is a folder as /outline leaves a file: its README, what frames the
// whole, and an entry an idea, numbered where the order is the idea, a
// folder where an idea is two; and a file that starts with a dot, which
// no list shows.
var gate = map[string]string{
	"README":            "release gates\n",
	"01-skipped":        "a skipped check is no pass\n",
	"02-not-raised/why": "the bot never saw it\n",
	"02-not-raised/fix": "rerun it\n",
	"03-merge-gate":     "merge waits on review\n",
	".hidden":           "not listed\n",
}

// gated is gate's rows as the lens shows them: its README's title, then
// its entries, their NN- off.
const gated = "release gates|skipped|not-raised|merge-gate"

// plant writes files under dir, each at its path, its folders made.
func plant(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestLensFolder: a folder is read whole, as one note is (listed): its
// README's parts first, the folder's own, then each entry in the order of
// its name, its NN- off, a folder's entries under it and a file's parts,
// what its reader reads as its title a paragraph, for its name heads it;
// what starts with a dot is left out. A key on a row says the row to cur
// and keeps the lens on the folder; a save in a folder under it is heard;
// ed's unsaved text of a note in it is what shows; and Tab sets it for the
// eye, a doc.
func TestLensFolder(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	folder := filepath.Join(dir, "gate")
	plant(t, folder, gate)
	put(home, "cur", folder+"\n")
	press, until, _ := lensOn(t, home, dir, "-s")
	shown := func(text string) func(drawn) bool {
		return func(d drawn) bool {
			return d.find(func(k *outline.Node) bool {
				return k.Text == text
			}) != nil
		}
	}

	d := until("no outline of the folder", shows("outline"))
	if d.Tree.Kind != "outline" || d.rows() != gated {
		t.Fatalf("the folder's outline: %q %q", d.Tree.Kind, d.rows())
	}
	var kinds []string
	for _, k := range d.Tree.Kids {
		kinds = append(kinds, k.Kind)
	}
	if got := strings.Join(kinds, " "); got != "title file dir file" {
		t.Errorf("the folder's parts are %q", got)
	}
	skipped, raised := d.Tree.Kids[1], d.Tree.Kids[2]
	if skipped.ID != filepath.Join(folder, "01-skipped") ||
		len(skipped.Kids) != 1 || skipped.Kids[0].Kind != "para" {
		t.Errorf("a file in it: %s, its parts %v", skipped.ID,
			skipped.Kids)
	}
	if len(raised.Kids) != 2 || raised.Kids[0].Text != "fix" ||
		raised.Kids[1].Text != "why" {
		t.Errorf("a folder in it holds %v", raised.Kids)
	}
	if shown("not listed")(d) {
		t.Error("a file that starts with a dot is shown")
	}

	press(outline.Key{Name: "FOCUS"})
	why := filepath.Join(folder, "02-not-raised", "why")
	press(outline.Key{Node: why})
	d = until("a key on a row", func(d drawn) bool {
		c := d.find(marked)
		return c != nil && c.ID == why
	})
	if d.rows() != gated {
		t.Errorf("a move left the folder for %q", d.rows())
	}
	if got := said(home, "cur"); got != why {
		t.Errorf("a key on a row said %q, not %q", got, why)
	}

	os.WriteFile(why, []byte("the bot was down\n"), 0o644)
	d = until("a save in a folder under it", shown("the bot was down"))
	if d.rows() != gated {
		t.Errorf("a save left the folder for %q", d.rows())
	}

	put(home, "text", "merge waits on ci\n")
	put(home, "unsaved", filepath.Join(folder, "03-merge-gate")+"\n")
	d = until("no text as ed holds it", shown("merge waits on ci"))
	if !strings.Contains(d.Status, "unsaved") {
		t.Errorf("ed's text, and the word is %q", d.Status)
	}
	os.Remove(filepath.Join(home, ".config", "sys", "unsaved", "none"))
	until("ed let go, and the file is not shown",
		shown("merge waits on review"))

	press(outline.Key{Name: "TAB"})
	d = until("Tab showed no render", shows("render"))
	if d.Tree.Kind != "doc" || d.rows() != gated {
		t.Errorf("the folder's render: %q %q", d.Tree.Kind, d.rows())
	}
}

// TestLensFolderReads: in a folder a file is read by the reader for its
// kind, as alone, a Go file by its declarations; but not by a reader that
// is a program, Python's, too slow for every file, nor when no reader
// knows it, a script by its #!, nor when it is no note, a zero byte in it,
// each of those its name alone. A link back to a folder it is in is not
// followed round. Past a megabyte the read stops, the word saying where,
// but a file too big to be a note is passed by, unread; and an empty
// folder says so.
func TestLensFolderReads(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{
		"f.go":   "package f\n\n// F is one.\nfunc F() {}\n",
		"m.py":   "def f():\n    pass\n",
		"script": "#!/bin/sh\necho hi\n",
		"zero":   "a\x00b\n",
	})
	if err := os.Symlink(dir, filepath.Join(dir, "up")); err != nil {
		t.Fatal(err)
	}
	put(home, "cur", dir+"\n")
	_, until, _ := lensOn(t, home, dir, "outline", "-s")
	d := until("no outline of the folder", shows("outline"))
	var got []string
	for _, k := range d.Tree.Kids {
		got = append(got, fmt.Sprintf("%s %s %d", k.Text, k.Kind,
			len(k.Kids)))
	}
	want := "f.go file 2|m.py file 0|script file 0|up dir 0|zero file 0"
	if strings.Join(got, "|") != want {
		t.Errorf("what is read:\n%s\nwant:\n%s",
			strings.Join(got, "|"), want)
	}

	big := t.TempDir()
	plant(t, big, map[string]string{
		"a": strings.Repeat("\n", 2<<20),
		"b": strings.Repeat("\n", 600_000),
		"c": strings.Repeat("\n", 600_000),
	})
	put(home, "cur", big+"\n")
	_, until, _ = lensOn(t, home, big, "outline", "-s")
	d = until("no outline of a big folder", shows("outline"))
	stop := "over a megabyte, read to " + filepath.Join(big, "c")
	if d.rows() != "a|b|c" || !strings.Contains(d.Status, stop) {
		t.Errorf("past a megabyte: %q, the word %q", d.rows(),
			d.Status)
	}

	empty := t.TempDir()
	put(home, "cur", empty+"\n")
	_, until, _ = lensOn(t, home, empty, "outline", "-s")
	d = until("nothing drawn of an empty folder", shows("outline"))
	if len(d.Tree.Kids) != 1 || d.Tree.Kids[0].Kind != "waits" ||
		d.Tree.Kids[0].Text != "an empty folder" {
		t.Errorf("an empty folder: %q", d.rows())
	}
}

// TestLensDrawsOnce: a key on a row draws the lens once, the cursor there,
// and nothing after it: its own write to cur, which wakes it, changes
// nothing it shows, so it draws nothing again.
func TestLensDrawsOnce(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, "note")
	os.WriteFile(file, []byte(note), 0o644)
	put(home, "cur", file+":1\n")
	press, draws, _ := lensDraws(t, home, dir, "outline", "-s")
	<-draws
	press(outline.Key{Name: "FOCUS"})
	press(outline.Key{Node: outline.At(file, 5)})
	if n := quiet(draws); n != 1 {
		t.Errorf("a key on a row drew %d times, not once", n)
	}
}

// TestLensDiff: every row of the diff holds the cursor, the file's header,
// a hunk's head and a removed line too, which name no line of the file as
// it is now: a key on one draws the cursor there and says nothing to cur,
// while a key on a line kept or added says its address. A move makes
// nothing, so git runs no more, and a key draws once, its own word to cur
// waking the lens to nothing new.
func TestLensDiff(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	git := func(args ...string) {
		t.Helper()
		c := exec.Command(real, append([]string{"-C", dir,
			"-c", "user.name=t", "-c", "user.email=t@t"},
			args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	file := filepath.Join(dir, "f")
	os.WriteFile(file, []byte("a\nb\nc\n"), 0o644)
	git("init", "-q")
	git("add", "f")
	git("commit", "-qm", "f")
	os.WriteFile(file, []byte("a\nc\nd\n"), 0o644) // b removed, d added
	put(home, "cur", file+"\n")
	// a git that counts its runs
	bin, runs := t.TempDir(), filepath.Join(t.TempDir(), "runs")
	os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\n"+
		"echo >>"+runs+"\nexec "+real+" \"$@\"\n"), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	ran := func() int {
		b, _ := os.ReadFile(runs)
		return strings.Count(string(b), "\n")
	}
	press, draws, ended := lensDraws(t, home, dir, "diff", "-s")
	next := func(why string) drawn {
		t.Helper()
		return waits(t, draws, ended, why,
			func(drawn) bool { return true })
	}
	d := next("no diff")
	row := func(kind string) *outline.Node {
		return d.find(func(k *outline.Node) bool {
			return k.Kind == kind
		})
	}
	head, del, kept, add := row("hunk"), row("del"), row("same"),
		row("add")
	if head == nil || del == nil || kept == nil || add == nil {
		t.Fatalf("the diff: %q", d.rows())
	}
	was := ran()
	for _, r := range []*outline.Node{head, del, add} {
		press(outline.Key{Node: r.ID})
		if c := next("a key on " + r.Text).find(marked); c == nil ||
			c.ID != r.ID {
			t.Errorf("a key on %q: the cursor is on %v", r.Text, c)
		}
	}
	if n := ran() - was; n != 0 {
		t.Errorf("three moves ran git %d times", n)
	}
	if got := said(home, "cur"); got != file {
		t.Errorf("moves without the eye said %q to cur", got)
	}
	press(outline.Key{Name: "FOCUS"})
	quiet(draws)
	press(outline.Key{Node: kept.ID})
	if n := quiet(draws); n != 1 {
		t.Errorf("a key on a kept line drew %d times, not once", n)
	}
	if got := said(home, "cur"); got != kept.ID {
		t.Errorf("a key on a kept line said %q, not %q", got, kept.ID)
	}
	press(outline.Key{Node: del.ID})
	if n := quiet(draws); n != 1 || said(home, "cur") != kept.ID {
		t.Errorf("a key on a removed line drew %d times, cur %q", n,
			said(home, "cur"))
	}
}

// TestLensOpen: enter, a right click's too, opens where the lens is, by
// p, as a right click opens a word in any pane; in a doc, the word the
// click fell on. A p on $PATH that writes down what it is handed stands
// in for the real one.
func TestLensOpen(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, "f.go")
	os.WriteFile(file, []byte("package f\n\n// F is one.\nfunc F() {}\n"),
		0o644)
	put(home, "cur", file+"\n")
	bin, handed := t.TempDir(), filepath.Join(t.TempDir(), "handed")
	os.WriteFile(filepath.Join(bin, "p"), []byte("#!/bin/sh\n"+
		"echo \"$@\" >>"+handed+"\n"), 0o755)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	press, until, _ := lensOn(t, home, dir, "render", "-s")
	until("no doc of f.go", func(d drawn) bool {
		return d.Tree.Kind == "doc"
	})
	// opened is whether p was handed want, within a few seconds
	opened := func(want string) bool {
		for end := time.Now().Add(5 * time.Second); ; {
			if b, _ := os.ReadFile(handed); string(b) == want {
				return true
			}
			if time.Now().After(end) {
				return false
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	press(outline.Key{Name: "ENTER", Text: "fmt.Println"})
	if !opened("fmt.Println\n") {
		t.Fatal("enter on a word in the doc opened no word")
	}
	press(outline.Key{Name: "ENTER"})
	if !opened("fmt.Println\n" + file + "\n") {
		t.Error("enter on no word opened not where the lens is")
	}
}

// TestRender: studio render writes a note's render as a page, the tree the
// lens's render makes drawn by its kind: a note of parts and messages, its
// picture; any other note, and a program, its parts set for the eye, a
// section and a declaration a node, an address as code, a row a name and
// what is said of it, a step ticked when done, an item its writer
// numbered by its number, with no dot, a word stressed strong; and under
// it the text it was read from, with the words that render it again. A
// folder's render is its README's title and each entry a node, its id its
// name, as page/list makes one, and under it the files it was read from, a
// path a line.
func TestRender(t *testing.T) {
	studio, dir := built(t), t.TempDir()
	render := func(name, text string, wants ...string) {
		t.Helper()
		file := filepath.Join(dir, name)
		os.WriteFile(file, []byte(text), 0o644)
		out, err := exec.Command(studio, "render", file).Output()
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range append(wants, "studio render "+file) {
			if !strings.Contains(string(out), want) {
				t.Errorf("%s: no %q on the page", name, want)
			}
		}
	}
	render("note", note, "<h1>t</h1>", `<svg class="picture"`)
	render("doc", "a doc\n  said of it\n\nsee `view/doc.go`\n\n"+
		"keys\n  j  down\n- [x] done\n- [ ] not\n"+
		"2) **key**, to the program\n",
		"<h1>a doc</h1>", "<p>said of it</p>",
		"see <code>view/doc.go</code>", `<details id="keys" open>`,
		"<dt>j</dt>", `<li class="step done">done`,
		`<li class="step">not`,
		`<li class="num">2) <strong>key</strong>, to the program`)
	render("f.go", "package f\n\n// T is one.\ntype T struct{}\n",
		"<h1>package f</h1>", `<details id="t" open>`,
		"<code>type <b>T</b> struct</code>", "<p>T is one.</p>")

	folder := filepath.Join(dir, "gate")
	plant(t, folder, gate)
	out, err := exec.Command(studio, "render", folder).Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<h1>release gates</h1>",
		`<details id="skipped" open>`,
		`<details id="not-raised" open>`,
		"<summary><h3>why</h3></summary>",
		"<p>the bot never saw it</p>",
		"<pre>README\n01-skipped\n02-not-raised\n02-not-raised/fix\n" +
			"02-not-raised/why\n03-merge-gate</pre>",
		"studio render " + folder} {
		if !strings.Contains(string(out), want) {
			t.Errorf("gate: no %q on the page", want)
		}
	}
}
