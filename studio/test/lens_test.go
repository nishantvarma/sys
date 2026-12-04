package test

import (
	"encoding/json"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"sys/outline"
)

// note is the case carried through, design/view in its own words, as
// little of it as a lens needs: a title, and a section of a paragraph and
// a row.
const note = `view: a program and its view

Messages
  plain data, a line each
  to the view  draw, ask
`

// pictured is note as a picture: a lane each for the program and the
// view, a box in each, and the messages between them.
const pictured = `view: a program and its view

program
  fm
    → terminal  draw
view
  terminal
    → fm  key
`

// view is design/view as /outline leaves a file: a folder, its README the
// whole, numbered where the order is the idea, a folder where an idea is
// two; and a file that starts with a dot, which no list shows.
var view = map[string]string{
	"README":           "view: a program and its view\n",
	"01-messages":      "plain data, a line each\n",
	"02-holds/program": "the data and the cursor\n",
	"02-holds/view":    "how it shows\n",
	".draft":           "a draft\n",
}

// term is the terminal's view as code, a file of each kind: Go, a method
// after a func; Python, a docstring of paragraphs, a def, and a class of
// a field and a def; a script; and a program built beside them.
var term = map[string]string{
	"term.go": `package term

// Term is a view on the terminal.
type Term struct{}

func New() *Term { return &Term{} }

func (t *Term) Draw() {
	return
}
`,
	"term.py": `"""term: a view on the terminal.

A program says what to show.

A view draws it, and hands
back what was done.

Kinds, never looks.
"""


def draw(tree):
    pass


class Term:
    width = 80

    def key(self):
        pass
`,
	"show": "#!/bin/sh\nexec studio show -s\n",
	"term": "\x7fELF\x00",
}

// drawn is one draw of the lens's, as its view hears it.
type drawn struct {
	Tree   outline.Node
	Status string
	State  []string
}

// seen is a draw as text, its paths from dir: the tree's kind and what it
// is on; its parts, a line each, two spaces a level, its kind, its text
// from its runs, a name between stars, and again after ≠ where they
// differ, its tags, its id, ◂ on the cursor's; and, as the view's status
// line says them, the lens, its tally and its word.
func seen(d drawn, dir string) string {
	var parts func(ns []*outline.Node, depth int) string
	parts = func(ns []*outline.Node, depth int) string {
		s := ""
		for _, n := range ns {
			text, whole := n.Text, ""
			if len(n.Runs) > 0 {
				text = ""
				for _, r := range n.Runs {
					whole += r.Text
					if r.Kind == "name" {
						text += "*" + r.Text + "*"
					} else {
						text += r.Text
					}
				}
				if whole != n.Text {
					text += " ≠ " + n.Text
				}
			}
			if len(n.Tags) > 0 {
				text += " [" + strings.Join(n.Tags, " ") + "]"
			}
			s += strings.Repeat("  ", depth) + n.Kind + " " +
				text + "   " + n.ID
			if n.Cur {
				s += " ◂"
			}
			s += "\n" + parts(n.Kids, depth+1)
		}
		return s
	}
	s := strings.TrimSpace(d.Tree.Kind+" "+d.Tree.Text) + "\n" +
		parts(d.Tree.Kids, 1) +
		strings.Join(d.State, " ") + ": " + d.Status + "\n"
	return strings.ReplaceAll(s, dir+"/", "")
}

// put writes the window none's state of a kind under home, cur, unsaved
// or text, whole, as a program writes it; gone takes it away.
func put(home, kind, s string) {
	p := filepath.Join(home, ".local/state/sys", kind, "none")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p+".new", []byte(s), 0o644)
	os.Rename(p+".new", p)
}

func gone(home, kind string) {
	os.Remove(filepath.Join(home, ".local/state/sys", kind, "none"))
}

// cur is what cur says, from dir, as a line.
func cur(home, dir string) string {
	b, _ := os.ReadFile(filepath.Join(home, ".local/state/sys/cur/none"))
	return "cur: " + strings.TrimPrefix(strings.TrimSpace(string(b)),
		dir+"/") + "\n"
}

// lens is studio show, args after it, at the end of a pipe in dir, as a
// host runs it, home its home and no tmux to reach: a way to press a key,
// and each draw as it comes, as a view takes it, the cursor alone moving
// the tree drawn last; ended is closed as the lens ends.
func lens(t *testing.T, studio, home, dir string, args ...string) (
	press func(outline.Key), draws <-chan drawn, ended <-chan struct{}) {
	c := exec.Command(studio, append([]string{"show"}, args...)...)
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
		var last *outline.Node
		for {
			var m struct {
				Draw *struct {
					Tree   *outline.Node
					Status string
					State  []string
					Cur    []int
				}
			}
			if dec.Decode(&m) != nil {
				return
			}
			d := m.Draw
			if d == nil {
				continue
			}
			if d.Tree != nil {
				last = d.Tree
			} else {
				outline.Place(last, d.Cur)
			}
			var tree outline.Node // a copy: the next draw moves it
			b, _ := json.Marshal(last)
			json.Unmarshal(b, &tree)
			ds <- drawn{tree, d.Status, d.State}
		}
	}()
	enc := json.NewEncoder(in)
	press = func(k outline.Key) {
		enc.Encode(map[string]outline.Key{"key": k})
	}
	return press, ds, end
}

// next is the next draw, within a few seconds; false for none, or the
// lens's end.
func next(draws <-chan drawn, ended <-chan struct{}) (drawn, bool) {
	select {
	case d := <-draws:
		return d, true
	case <-ended:
	case <-time.After(5 * time.Second):
	}
	return drawn{}, false
}

// last is the lens's last draw as look says it, each call taking the
// draws come since; and its end, once it has ended.
func last(draws <-chan drawn, ended <-chan struct{},
	look func(drawn) string) func() string {
	got := "nothing drawn\n"
	return func() string {
		for {
			select {
			case d := <-draws:
				got = look(d)
				continue
			default:
			}
			select {
			case <-ended:
				return got + "the lens ended\n"
			default:
				return got
			}
		}
	}
}

// quiet is how many draws come until none has for half a second.
func quiet(draws <-chan drawn) int {
	for n := 0; ; n++ {
		select {
		case <-draws:
		case <-time.After(500 * time.Millisecond):
			return n
		}
	}
}

// committed makes dir a git repository, all it holds committed.
func committed(t *testing.T, dir string) {
	t.Helper()
	for _, args := range [][]string{{"init", "-q"}, {"add", "."},
		{"commit", "-qm", "the folder"}} {
		c := exec.Command("git", "-C", dir, "-c", "user.name=t",
			"-c", "user.email=t@t")
		c.Args = append(c.Args, args...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

// key is keys pressed in turn, a key by its name, or a move to a row by
// its id, as a view sends them.
func key(press func(outline.Key), keys ...outline.Key) func() {
	return func() {
		for _, k := range keys {
			press(k)
		}
	}
}

var (
	tab   = outline.Key{Name: "TAB"}
	focus = outline.Key{Name: "FOCUS"}
)

// TestLens: bare, studio show turns its lenses on the note ed holds, as
// a frame's Tab turns its tabs: to the next, then back.
func TestLens(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	committed(t, dir)
	file := filepath.Join(dir, "note")
	put(home, "cur", file+":4\n")
	press, draws, ended := lens(t, studio, home, dir, "-s")
	look := func(d drawn) string { return seen(d, dir) + cur(home, dir) }
	rendered := `outline note
  title view: a program and its view   note:1
  section Messages   note:3
    para plain data, a line each   note:4 ◂
    row to the view   note:5
      para draw, ask   note:5
render 5: a note, by its parts
cur: note:4
`
	unsaved := func() {
		put(home, "text", note+"  to the program  key\n")
		put(home, "unsaved", file+"\n")
	}
	walk(t, last(draws, ended, look), []step{
		{func() {}, rendered},
		{unsaved, `outline note
  title view: a program and its view   note:1
  section Messages   note:3
    para plain data, a line each   note:4 ◂
    row to the view   note:5
      para draw, ask   note:5
    row to the program   note:6
      para key   note:6
render 7: a note, by its parts, as ed holds it unsaved
cur: note:4
`},
		{func() { gone(home, "unsaved") }, rendered},
		{key(press, tab), `note
  waits no change since the last commit, or not tracked   diff#1
diff: git diff, against the last commit
cur: note:4
`},
		{key(press, tab), rendered},
		{key(press, focus, outline.Key{Node: outline.At(file, 3)}),
			`outline note
  title view: a program and its view   note:1
  section Messages   note:3 ◂
    para plain data, a line each   note:4
    row to the view   note:5
      para draw, ask   note:5
render 5: a note, by its parts
cur: note:3
`},
	})
	press(outline.Key{Name: "q"})
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("q outside a frame did not end the lens")
	}
}

// TestLensHelp: ? shows the lens's keys as rows, and esc gives it back.
func TestLensHelp(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	put(home, "cur", filepath.Join(dir, "note")+"\n")
	press, draws, ended := lens(t, studio, home, dir, "-s")
	// one row: the rest are the key table's,
	// `studio/4-lens/36-help/01-lenskeys.go`
	const row = "?      help"
	look := func(d drawn) string { // its status line, and the row if held
		s := strings.Join(d.State, " ") + ": " + d.Status + "\n"
		for _, k := range d.Tree.Kids {
			if k.Text == row {
				s += "a row: " + row + "\n"
			}
		}
		return s
	}
	walk(t, last(draws, ended, look), []step{
		{func() {}, "render 5: a note, by its parts\n"},
		{key(press, outline.Key{Name: "?"}),
			"help: lens — keys: esc closes\na row: " + row + "\n"},
		{key(press, outline.Key{Name: "ESC"}),
			"render 5: a note, by its parts\n"},
	})
}

// TestLensOne: a lens named shows alone, and its Tab, a frame's, says why.
func TestLensOne(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	put(home, "cur", filepath.Join(dir, "note")+"\n")
	press, draws, ended := lens(t, studio, home, dir, "render", "-s")
	look := func(d drawn) string { // its status line
		return strings.Join(d.State, " ") + ": " + d.Status + "\n"
	}
	walk(t, last(draws, ended, look), []step{
		{func() {}, "render 5: a note, by its parts\n"},
		{key(press, tab), "render 5: no tabs outside a frame\n"},
	})
}

// TestLensKinds: a thing is read by its kind's reader, a folder whole,
// level by level, so that where the megabyte runs out each level above is
// whole, and what is left waits.
func TestLensKinds(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"pictured": pictured,
		"new.go":       "package term\n\nfunc New() *Term {\n",
		"big/kinds":    strings.Repeat("\n", 600_000),
		"big/log":      strings.Repeat("\n", 2<<20),
		"big/messages": strings.Repeat("\n", 600_000),
		"deep/a/one":   strings.Repeat("\n", 600_000),
		"deep/a/two":   strings.Repeat("\n", 600_000),
		"deep/b":       "b: a note\n"})
	plant(t, filepath.Join(dir, "term"), term)
	os.Symlink(filepath.Join(dir, "term"),
		filepath.Join(dir, "term", "up"))
	os.Mkdir(filepath.Join(dir, "empty"), 0o755)
	for _, c := range []struct{ at, want string }{
		{"pictured", `picture pictured
  line view: a program and its view   pictured:1
  line program   pictured:3
    line fm   pictured:4
      line → terminal  draw   pictured:5
  line view   pictured:6
    line terminal   pictured:7
      line → fm  key   pictured:8
render 7: a note's picture
`},
		{"term/term.go:9", `outline term/term.go
  title package term   term/term.go:1
  type type *Term* struct   term/term.go:3
    para Term is a view on the terminal.   term/term.go:3
    func func (t *Term) *Draw*()   term/term.go:8 ◂
  func func *New*() *Term   term/term.go:6
render 5: Go, by its declarations
`},
		{"new.go", `outline new.go
  title package term   new.go:1
  func func *New*() *Term   new.go:3
render 2: Go, by its declarations: new.go:3: expected '}', found 'EOF'
`},
		{"term/term.py", `outline term/term.py
  title term: a view on the terminal.   term/term.py:1
  para A program says what to show.   term/term.py:3
  para A view draws it, and hands back what was done.   term/term.py:5
  para Kinds, never looks.   term/term.py:8
  func def *draw*(tree)   term/term.py:12
  type class *Term*   term/term.py:16
    value *width* = 80   term/term.py:17
    func def *key*()   term/term.py:19
render 8: Python, by its classes and defs
`},
		{"term/show", `outline term/show
  line #!/bin/sh   term/show:1
  line exec studio show -s   term/show:2
render 2: a text, by its indent
`},
		{"term", `outline term
  file show   term/show
  file term   term/term
  file term.go   term/term.go
    para package term   term/term.go:1
    type type *Term* struct   term/term.go:3
      para Term is a view on the terminal.   term/term.go:3
      func func (t *Term) *Draw*()   term/term.go:8
    func func *New*() *Term   term/term.go:6
  file term.py   term/term.py
  dir up   term/up
render 10: a folder, by its entries
`},
		{"big", `outline big
  file kinds   big/kinds
  file log   big/log
  waits messages   big/messages
render 3: a folder, by its entries: over a megabyte, read to big/messages
`},
		{"deep", `outline deep
  dir a   deep/a
    file one   deep/a/one
    waits two   deep/a/two
  file b   deep/b
    para b: a note   deep/b:1
render 5: a folder, by its entries: over a megabyte, read to deep/a/two
`},
		{"empty", `empty
  waits an empty folder   render#1
render: a folder, by its entries
`},
	} {
		put(home, "cur", filepath.Join(dir, c.at)+"\n")
		_, draws, ended := lens(t, studio, home, dir, "render", "-s")
		d, _ := next(draws, ended)
		if got := seen(d, dir); got != c.want {
			t.Errorf("%s: got\n%s\nwant\n%s", c.at, got, c.want)
		}
	}
}

// TestLensMany: a folder of many entries, each named and not read, as a
// buildout's Python files are, pays each entry's path, so its read stops
// at the megabyte all the same, at the entry whose path spends it.
func TestLensMany(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	at := func(i int) string {
		return filepath.Join(dir, fmt.Sprintf("%05d%s.py", i,
			strings.Repeat("n", 200)))
	}
	n := 0
	for paid := 0; paid <= outline.Big; n++ {
		if err := os.WriteFile(at(n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		paid += len(at(n))
	}
	put(home, "cur", dir+"\n")
	_, draws, ended := lens(t, studio, home, dir, "render", "-s")
	d, _ := next(draws, ended)
	got := strings.Join(d.State, " ") + ": " + d.Status
	want := fmt.Sprintf("render %d: a folder, by its entries: over a"+
		" megabyte, read to %s", n-1, at(n-1))
	if got != want {
		t.Errorf("got %q\nwant %q", got, want)
	}
}

// TestLensFolder: a folder read whole follows its files, a move staying
// the lens's own, said to no one, for fm is a folder's outline.
func TestLensFolder(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	folder := filepath.Join(dir, "view")
	plant(t, folder, view)
	put(home, "cur", folder+"\n")
	press, draws, ended := lens(t, studio, home, dir, "-s")
	look := func(d drawn) string { return seen(d, dir) + cur(home, dir) }
	program := filepath.Join(folder, "02-holds", "program")
	saved := func() {
		os.WriteFile(program, []byte("the data, the cursor and the"+
			" selection\n"), 0o644)
	}
	unsaved := func() {
		put(home, "text", "plain data, a JSON line each\n")
		put(home, "unsaved", filepath.Join(folder, "01-messages")+"\n")
	}
	walk(t, last(draws, ended, look), []step{
		{func() {}, `outline view
  title view: a program and its view   view/README:1
  file messages   view/01-messages
    para plain data, a line each   view/01-messages:1
  dir holds   view/02-holds
    file program   view/02-holds/program
      para the data and the cursor   view/02-holds/program:1
    file view   view/02-holds/view
      para how it shows   view/02-holds/view:1
render 8: a folder, by its entries
cur: view
`},
		{key(press, focus, outline.Key{Node: program}), `outline view
  title view: a program and its view   view/README:1
  file messages   view/01-messages
    para plain data, a line each   view/01-messages:1
  dir holds   view/02-holds
    file program   view/02-holds/program ◂
      para the data and the cursor   view/02-holds/program:1
    file view   view/02-holds/view
      para how it shows   view/02-holds/view:1
render 8: a folder, by its entries
cur: view
`},
		{saved, `outline view
  title view: a program and its view   view/README:1
  file messages   view/01-messages
    para plain data, a line each   view/01-messages:1
  dir holds   view/02-holds
    file program   view/02-holds/program ◂
      para the data, the cursor and the selection   view/02-holds/program:1
    file view   view/02-holds/view
      para how it shows   view/02-holds/view:1
render 8: a folder, by its entries
cur: view
`},
		{unsaved, `outline view
  title view: a program and its view   view/README:1
  file messages   view/01-messages
    para plain data, a JSON line each   view/01-messages:1
  dir holds   view/02-holds
    file program   view/02-holds/program ◂
      para the data, the cursor and the selection   view/02-holds/program:1
    file view   view/02-holds/view
      para how it shows   view/02-holds/view:1
render 8: a folder, by its entries, as ed holds it unsaved
cur: view
`},
		{func() { gone(home, "unsaved") }, `outline view
  title view: a program and its view   view/README:1
  file messages   view/01-messages
    para plain data, a line each   view/01-messages:1
  dir holds   view/02-holds
    file program   view/02-holds/program ◂
      para the data, the cursor and the selection   view/02-holds/program:1
    file view   view/02-holds/view
      para how it shows   view/02-holds/view:1
render 8: a folder, by its entries
cur: view
`},
	})
}

// TestLensDrawsOnce: a key on a row draws once, its word to cur no news.
func TestLensDrawsOnce(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	file := filepath.Join(dir, "note")
	put(home, "cur", file+":1\n")
	press, draws, ended := lens(t, studio, home, dir, "render", "-s")
	if _, ok := next(draws, ended); !ok {
		t.Fatal("the lens drew nothing")
	}
	press(focus)
	press(outline.Key{Node: outline.At(file, 3)})
	if n := quiet(draws); n != 1 {
		t.Errorf("a key on a row drew %d times, not once", n)
	}
}

// TestLensNewer: a folder's tree is made again when something in it is
// newer, and not otherwise: a wake as cur changes is none, and a move is
// none. A note changed under its old stamp is
// not read again, one stamped now is, and so is a file made.
func TestLensNewer(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{
		"a": "alpha: a note\n\nOne part\n  its text\n"})
	a, old := filepath.Join(dir, "a"), time.Now().Add(-time.Hour)
	os.Chtimes(a, old, old)
	os.Chtimes(dir, old, old)
	put(home, "cur", dir+"\n")
	_, draws, ended := lens(t, studio, home, dir, "-s")
	if _, ok := next(draws, ended); !ok {
		t.Fatal("the lens drew nothing")
	}
	stale := func() { // new text, the old stamp, set before the close
		f, err := os.OpenFile(a, os.O_WRONLY|os.O_TRUNC, 0)
		if err != nil {
			t.Fatal(err)
		}
		f.WriteString("alpha: a note\n\nTwo parts\n  its text\n")
		os.Chtimes(a, old, old)
		f.Close()
	}
	saved := func() {
		text := []byte("alpha: a note\n\nThree parts\n")
		os.WriteFile(a, text, 0o644)
	}
	added := func() {
		b := filepath.Join(dir, "b")
		os.WriteFile(b, []byte("beta: a note\n"), 0o644)
	}
	for i, s := range []struct {
		do    func()
		draws int
	}{{stale, 0}, {saved, 1}, {added, 1}} {
		s.do()
		if got := quiet(draws); got != s.draws {
			t.Errorf("step %d: %d draws, want %d", i, got, s.draws)
		}
	}
}

// TestLensDiff: a diff's rows all hold the cursor; the file's say it to cur.
// It diffs the file as saved, and says so while ed holds it unsaved.
func TestLensDiff(t *testing.T) {
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(dir, "note")
	plant(t, dir, map[string]string{"note": "Messages\n" +
		"  plain data, a line each\n  to the view  draw, ask\n"})
	committed(t, dir)
	held := "Messages\n  to the view  draw, ask\n  to the program  key\n"
	plant(t, dir, map[string]string{"note": held})
	put(home, "cur", file+"\n")
	put(home, "text", held)
	put(home, "unsaved", file+"\n")
	// a git that counts its runs
	bin, runs := t.TempDir(), filepath.Join(t.TempDir(), "runs")
	plant(t, bin, map[string]string{"git": "#!/bin/sh\necho >>" + runs +
		"\nexec " + real + " \"$@\"\n"})
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	ran := func() int {
		b, _ := os.ReadFile(runs)
		return strings.Count(string(b), "\n")
	}
	press, draws, ended := lens(t, studio, home, dir, "diff", "-s")
	diff := `note
  meta diff --git a/note b/note   diff#1
  meta index 3a3b767..8c1cbfb 100644   diff#2
  meta --- a/note   diff#3
  meta +++ b/note   diff#4
  hunk @@ -1,3 +1,3 @@   diff#5
  same  Messages   note:1
  del -  plain data, a line each   diff#7
  same    to the view  draw, ask   note:2
  add +  to the program  key   note:3
diff +1 −1: git diff, against the last commit, of the file as saved
cur: note
`
	if d, _ := next(draws, ended); seen(d, dir)+cur(home, dir) != diff {
		t.Fatalf("got\n%s\nwant\n%s", seen(d, dir)+cur(home, dir),
			diff)
	}
	// on is the row the cursor is on, as seen says it, and cur
	on := func(d drawn) string {
		for _, l := range strings.Split(seen(d, dir), "\n") {
			if strings.HasSuffix(l, " ◂") {
				return l + "\n" + cur(home, dir)
			}
		}
		return "no row holds the cursor\n" + cur(home, dir)
	}
	move := func(id string) func() {
		return key(press, outline.Key{Node: id})
	}
	was := ran()
	for i, s := range []step{
		{move("diff#5"), "  hunk @@ -1,3 +1,3 @@   diff#5 ◂\n" +
			"cur: note\n"},
		{move("diff#7"), "  del -  plain data, a line each" +
			"   diff#7 ◂\ncur: note\n"},
		{move(outline.At(file, 3)),
			"  add +  to the program  key   note:3 ◂\n" +
				"cur: note\n"},
		{key(press, focus, outline.Key{Node: outline.At(file, 2)}),
			"  same    to the view  draw, ask   note:2 ◂\n" +
				"cur: note:2\n"},
		{move("diff#7"), "  del -  plain data, a line each" +
			"   diff#7 ◂\ncur: note:2\n"},
	} {
		s.do()
		d, _ := next(draws, ended)
		if got := on(d); got != s.want {
			t.Fatalf("step %d: got\n%s\nwant\n%s", i, got, s.want)
		}
		if n := quiet(draws); n != 0 {
			t.Errorf("step %d: drawn %d times more", i, n)
		}
		if i == 2 && ran() != was {
			t.Errorf("three moves ran git %d times", ran()-was)
		}
	}
}

// TestLensOpen: enter hands p where the lens is, or the word a click is
// on; and the file, when that word, or the address the cursor's row
// starts with, names one beside the note.
func TestLensOpen(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"term.go": term["term.go"],
		"note": note + "1. `term.go` the view on a terminal\n"})
	row := outline.Key{Name: "ENTER",
		Node: outline.At(filepath.Join(dir, "note"), 6)}
	put(home, "cur", filepath.Join(dir, "note")+"\n")
	// a p that writes down what it is handed
	bin, handed := t.TempDir(), filepath.Join(t.TempDir(), "handed")
	plant(t, bin, map[string]string{"p": "#!/bin/sh\necho \"$@\" >>" +
		handed + "\n"})
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	press, draws, ended := lens(t, studio, home, dir, "render", "-s")
	if _, ok := next(draws, ended); !ok {
		t.Fatal("the lens drew nothing")
	}
	for _, c := range []struct {
		key  outline.Key
		want string
	}{
		{outline.Key{Name: "ENTER", Text: "view/term.go"},
			"view/term.go\n"},
		{outline.Key{Name: "ENTER"}, "view/term.go\n./note\n"},
		{outline.Key{Name: "ENTER", Text: "term.go"},
			"view/term.go\n./note\n./term.go\n"},
		{row, "view/term.go\n./note\n./term.go\n./term.go\n"},
	} {
		press(c.key)
		got := ""
		settle(func() bool {
			b, _ := os.ReadFile(handed)
			got = strings.ReplaceAll(string(b), dir, ".")
			return got == c.want
		})
		if got != c.want {
			t.Errorf("%+v: p was handed %q, not %q", c.key, got,
				c.want)
		}
	}
}

// svg is a picture as drawn, which sys/picture's own tests check.
var svg = regexp.MustCompile(`(?s)(<svg class="picture")[^>]*>.*</svg>`)

// TestRender: studio render pages the lens's render by kind, over its
// text, which ends the page, folded, escaped.
func TestRender(t *testing.T) {
	dir := t.TempDir()
	doc := "view: a program and its view\n" +
		"  A program says what to show, as `view/term.go` does, or " +
		"https://gioui.org.\n" +
		"\n" +
		"Messages\n" +
		"  plain data, a line each\n" +
		"  to the view  draw, ask\n" +
		"- [x] the terminal\n" +
		"- [ ] a page\n" +
		"1. draw, the tree, to the view\n" +
		"2) **key**, to the program\n"
	plant(t, dir, map[string]string{"note": doc, "pictured": pictured,
		"term/term.go": term["term.go"]})
	plant(t, filepath.Join(dir, "view"), view)
	for _, c := range []struct{ thing, want, text string }{
		{"note", `<main>
<h1>view: a program and its view</h1>
<div class="lead">
<p>A program says what to show, as <code>view/term.go</code> does, or ` +
			`<code><a href="https://gioui.org">` +
			`https://gioui.org</a></code>.</p>
</div>
<details id="messages" open>
<summary><h2>Messages</h2></summary>
<div>
<p>plain data, a line each</p>
<dl class="rows">
<dt>to the view</dt>
<dd><p>draw, ask</p>
</dd>
</dl>
</div>
</details>
<ul>
<li class="step done">the terminal
</li>
<li class="step">a page
</li>
<li class="num">1. draw, the tree, to the view
</li>
<li class="num">2) <strong>key</strong>, to the program
</li>
</ul>`, doc},
		{"pictured", `<main>
    <h1>view: a program and its view</h1>

    <details id="picture" open>
      <summary><h2>Parts and messages</h2></summary>
      <div>
<svg class="picture">…</svg>
      </div>
    </details>`, pictured},
		{"term/term.go", `<main>
<h1>package term</h1>
<details id="term" open>
<summary><h2><code>type <b>Term</b> struct</code></h2></summary>
<div>
<p>Term is a view on the terminal.</p>
<p><code>func (t *Term) <b>Draw</b>()</code></p>
</div>
</details>
<p><code>func <b>New</b>() *Term</code></p>`, term["term.go"]},
		{"view", `<main>
<h1>view: a program and its view</h1>
<details id="messages" open>
<summary><h2>messages</h2></summary>
<div>
<p>plain data, a line each</p>
</div>
</details>
<details id="holds" open>
<summary><h2>holds</h2></summary>
<div>
<details id="program" open>
<summary><h3>program</h3></summary>
<div>
<p>the data and the cursor</p>
</div>
</details>
<details id="view" open>
<summary><h3>view</h3></summary>
<div>
<p>how it shows</p>
</div>
</details>
</div>
</details>`, "README\n01-messages\n02-holds\n02-holds/program\n" +
			"02-holds/view"},
	} {
		cmd := exec.Command(studio, "render", c.thing)
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", c.thing, err)
		}
		page := string(out)
		page = page[strings.Index(page, "<main>"):]
		page, source, _ := strings.Cut(page, `<details id="source">`)
		page = svg.ReplaceAllString(strings.TrimSpace(page),
			"$1>…</svg>")
		text := "<pre>" + html.EscapeString(c.text) + "</pre>"
		if page != c.want || !strings.Contains(source, text) {
			t.Errorf("%s: got\n%s\nwant\n%s\nthen, folded, %s",
				c.thing, page, c.want, text)
		}
	}
}
