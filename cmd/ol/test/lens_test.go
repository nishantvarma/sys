package test

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"sys/lib/outline"
	"sys/lib/tty"
	sysview "sys/lib/view"
)

// note is the case carried through, doc/design/view in its own words, as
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

// view is doc/design/view as /outline leaves a file, a folder: its README,
// entries numbered where the order is the idea, a folder where an idea is
// two, and a file that starts with a dot, which no list shows.
var view = map[string]string{
	"README":           "view: a program and its view\n",
	"01-messages":      "plain data, a line each\n",
	"02-holds/program": "the data and the cursor\n",
	"02-holds/view":    "how it shows\n",
	".draft":           "a draft\n",
}

// term is the terminal's view as code, a file of each kind: Go, with a
// method after a func; Python, with a docstring, a def and a class; a
// script; and a program built beside them.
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
	"show": "#!/bin/sh\nexec ol -s\n",
	"term": "\x7fELF\x00",
}

// drawn is one draw of the lens's, as its view hears it.
type drawn struct {
	Tree   outline.Node
	Status string
	State  []string
}

// seen is a draw as text, its paths from dir: the tree's kind and what it
// is on; then a part a line, two spaces a level, with its kind, its text
// from its runs, a name between stars, ≠ and its text where the runs say
// otherwise, its tags, its id, ▪ on a row lit, and ◂ on the cursor's; then
// the status line, the lens, its tally and its word.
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
			if n.Sel {
				s += " ▪"
			}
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

// parts is a diff's draw as seen says it, its parts alone: its sections,
// their files and the files' hunks, or why it has none; and its status
// line.
func parts(d drawn, dir string) string {
	lines := strings.Split(seen(d, dir), "\n")
	rows, status := lines[1:len(lines)-2], lines[len(lines)-2]
	var out []string
	for _, l := range rows {
		switch strings.Fields(l)[0] {
		case "section", "file", "hunk", "waits":
			out = append(out, l)
		}
	}
	return strings.Join(append(out, status), "\n") + "\n"
}

// put writes the window none's state of a kind under home, cur, unsaved
// or text, whole, as a program does; gone takes it away.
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

// lens runs ol with args at the end of a pipe in dir, as a host does, with
// home as its home, no tmux, the test's $STUDIO, and the ifs an rc exports,
// a newline alone, as the shell ol starts from does. press sends a key;
// draws gives each draw as a view takes it, and ended is closed as the
// lens ends. A draw of the cursor alone moves it in the last tree.
func lens(t *testing.T, home, dir string, args ...string) (
	press func(outline.Key), draws <-chan drawn, ended <-chan struct{}) {
	c := exec.Command(ol, args...)
	c.Env = append(os.Environ(), "HOME="+home, "TMUX=", "TMUX_PANE=",
		"STUDIO="+os.Getenv("STUDIO"), "ifs=\n")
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

// last gives the lens's last draw as look says it, each call taking the
// draws that came since, and says so once the lens has ended.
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

// git runs git in dir with in as its input, as the lens runs it
// (`cmd/ol/5-diff/03-git.go:/func git/`), the tests' one way, and is what it
// says. A git that fails fails the test, but a merge that stops in
// conflict, exit 1, for that is a state a test makes.
func git(t *testing.T, dir, in string, args ...string) string {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	c.Stdin = strings.NewReader(in)
	out, err := c.CombinedOutput()
	var ee *exec.ExitError
	stopped := slices.Contains(args, "merge") && errors.As(err, &ee) &&
		ee.ExitCode() == 1
	if err != nil && !stopped {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// committed makes dir a git repository, all it holds committed.
func committed(t *testing.T, dir string) {
	t.Helper()
	git(t, dir, "", "init", "-q")
	git(t, dir, "", "add", ".")
	git(t, dir, "", "-c", "user.name=t", "-c", "user.email=t@t",
		"commit", "-qm", "the folder")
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

// TestLens: bare, ol shows the note as ed holds it, and Tab turns its lenses.
func TestLens(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	committed(t, dir)
	file := filepath.Join(dir, "note")
	put(home, "cur", file+":4\n")
	press, draws, ended := lens(t, home, dir, "-f", "-s")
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
  waits no change since the last commit   diff#1
diff: the repository's changes, as git says them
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

// TestLensHelp: ? shows the keys of the lens shown as rows, its own and
// every lens's, and esc gives it back. The diff's R is one: it reads git
// again, as every key but a move does, so ? listing it is its check.
func TestLensHelp(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	put(home, "cur", filepath.Join(dir, "note")+"\n")
	press, draws, ended := lens(t, home, dir, "diff", "-s")
	// two rows, the diff's R and every lens's ?: the rest are the key
	// tables', `cmd/ol/5-diff/12-diffkeys.go` and
	// `cmd/ol/8-keys/02-lenskeys.go`
	rows := []string{"R      read git again", "?      help"}
	look := func(d drawn) string { // its status line, and the rows held
		s := strings.Join(d.State, " ") + ": " + d.Status + "\n"
		for _, k := range d.Tree.Kids {
			if slices.Contains(rows, k.Text) {
				s += "a row: " + k.Text + "\n"
			}
		}
		return s
	}
	word := "diff: the repository's changes, as git says them\n"
	walk(t, last(draws, ended, look), []step{
		{func() {}, word},
		{key(press, outline.Key{Name: "?"}),
			"help: diff — keys: esc closes\na row: " + rows[0] +
				"\na row: " + rows[1] + "\n"},
		{key(press, outline.Key{Name: "ESC"}), word},
	})
}

// TestLensHelpOnce: ? lists a key once, though the lens and every lens bind
// it: the lens's own is the one that runs.
func TestLensHelpOnce(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	put(home, "cur", filepath.Join(dir, "note")+"\n")
	for _, c := range []struct{ lens, want string }{
		{"object", "1"},
		{"diff", "1"},
		{"render", "1"},
	} {
		press, draws, ended := lens(t, home, dir, c.lens, "-s")
		next(draws, ended)
		press(outline.Key{Name: "?"})
		d, _ := next(draws, ended)
		n := 0
		for _, k := range d.Tree.Kids {
			if strings.HasPrefix(k.Text, "ENTER") {
				n++
			}
		}
		same(t, c.lens+" enter rows", fmt.Sprint(n), c.want)
	}
}

// TestLensOne: a lens named shows alone, and outside a frame its Tab says
// why not.
func TestLensOne(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	put(home, "cur", filepath.Join(dir, "note")+"\n")
	press, draws, ended := lens(t, home, dir, "render", "-s")
	look := func(d drawn) string { // its status line
		return strings.Join(d.State, " ") + ": " + d.Status + "\n"
	}
	walk(t, last(draws, ended, look), []step{
		{func() {}, "render 5: a note, by its parts\n"},
		{key(press, tab), "render 5: no tabs outside a frame\n"},
	})
}

// TestLensThing: a lens is on the thing given, else on cur as it starts;
// -f follows cur from then on, as fm -f does.
func TestLensThing(t *testing.T) {
	dir := t.TempDir()
	plant(t, dir, map[string]string{"note": note,
		"other": "other: a note\n"})
	file, other := filepath.Join(dir, "note"), filepath.Join(dir, "other")
	for _, c := range []struct {
		cur  string // cur as the lens starts, "" for none
		args []string
		want string // what the lens is on once cur names other
	}{
		{"", []string{"render", "note"}, "note"},
		{file, []string{"render"}, "note"},
		{file, []string{"-f", "render"}, "other"},
		{"", []string{"-f", "render", "note"}, "other"},
	} {
		home := t.TempDir()
		if c.cur != "" {
			put(home, "cur", c.cur+"\n")
		}
		_, draws, ended := lens(t, home, dir, append(c.args, "-s")...)
		d, ok := next(draws, ended)
		if !ok {
			t.Fatalf("%v: the lens drew nothing", c.args)
		}
		put(home, "cur", other+"\n")
		at := filepath.Base(d.Tree.Text)
		on := func() string { // the thing the last draw is on
			for {
				select {
				case d := <-draws:
					at = filepath.Base(d.Tree.Text)
				default:
					return at
				}
			}
		}
		if got := holds(on, c.want); got != c.want {
			t.Errorf("%v: on %s, want %s", c.args, got, c.want)
		}
	}
}

// TestLensPrint: -p writes the tree once, a part a line, and a picture as
// it is drawn; a folder leaves out what git ignores, a program built in
// it; the diff is the repository's, whatever file it is on, an untracked
// folder a row; a thing gone says why, and fails.
func TestLensPrint(t *testing.T) {
	dir := t.TempDir()
	plant(t, dir, map[string]string{"note": note, "pictured": pictured,
		"term.go": term["term.go"], ".gitignore": "built\n"})
	plant(t, filepath.Join(dir, "view"), view)
	plant(t, filepath.Join(dir, "view"),
		map[string]string{"built": "a program, built\n"})
	committed(t, dir)
	held := note + "  to the program  key\n" // a row added since
	plant(t, dir, map[string]string{"note": held,
		"holds/program": "the data and the cursor\n"}) // and a folder
	diff := `section untracked   untracked
  file ? holds/   holds
section unstaged  +1 −0   unstaged
  file M note  +1 −0   note
    hunk view: a program and its view  +1 −0   unstaged#note@3
      same  Messages   note:3
      same    plain data, a line each   note:4
      same    to the view  draw, ask   note:5
      add +  to the program  key   note:6
`
	for _, c := range []struct{ args, want string }{
		{"note", `title view: a program and its view   note:1
section Messages   note:3
  para plain data, a line each   note:4
  row to the view   note:5
    para draw, ask   note:5
  row to the program   note:6
    para key   note:6
`},
		{"term.go", `title package term   term.go:1
type type Term struct   term.go:3
  para Term is a view on the terminal.   term.go:3
  func func (t *Term) Draw()   term.go:8
func func New() *Term   term.go:6
`},
		{"view", `title view: a program and its view   view/README:1
file messages   view/01-messages
  para plain data, a line each   view/01-messages:1
dir holds   view/02-holds
  file program   view/02-holds/program
    para the data and the cursor   view/02-holds/program:1
  file view   view/02-holds/view
    para how it shows   view/02-holds/view:1
`},
		{"pictured", `
          ╭──────────╮
program   │    fm    │
          ╰───┬──────╯
              │  ▲
              │  │
         draw │  │ key
              │  │
              ▼  │
          ╭──────┴───╮
view      │ terminal │
          ╰──────────╯

`},
		{"diff note", diff},
		{"diff term.go", diff},
		{"gone", `ol: stat ./gone: no such file or directory
exit status 1
`},
	} {
		cmd := exec.Command(ol, append([]string{"-p"},
			strings.Fields(c.args)...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "HOME="+t.TempDir(), "TMUX=",
			"TMUX_PANE=", "STUDIO=")
		out, err := cmd.CombinedOutput()
		got := strings.ReplaceAll(string(out), dir, ".")
		if err != nil {
			got += err.Error() + "\n"
		}
		same(t, "ol -p "+c.args, got, c.want)
	}
}

// TestLensTab: in a frame's slot a lens's Tab runs l last, and q, esc, or left
// as the view hands it on, l fm, told the slot, as ed's do, but esc after d
// only takes d back; and e runs e on the row's line, a removed line's its
// hunk's, or says why not.
func TestLensTab(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	committed(t, dir)
	plant(t, dir, map[string]string{"note": strings.Replace(note,
		"draw, ask", "draw", 1)})
	file := filepath.Join(dir, "note")
	// an l that writes down its slot and its words, and an e its words
	bin := t.TempDir()
	ran := stubs(t, bin, "e", "l")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("STUDIO", "view")
	del := "unstaged#" + file + "@2.4"
	for _, c := range []struct{ lens, row, keys, ran, word string }{
		{"render", "", "TAB", "view l last\n", ""},
		{"render", "", "q", "view l fm\n", ""},
		{"render", "", "LEFT", "view l fm\n", ""},
		{"render", "", "ESC", "view l fm\n", ""},
		{"diff", del, "d ESC TAB", "view l last\n", ""},
		{"diff", del, "d ESC ESC", "view l fm\n", ""},
		{"render", file + ":5", "e", "e " + file + ":5\n", ""},
		{"diff", del, "e", "e " + file + ":2\n", ""},
		{"diff", "unstaged", "e", "", "no text to edit here"},
	} {
		os.Remove(ran)
		put(home, "cur", file+"\n")
		press, draws, ended := lens(t, home, dir, c.lens, "-s")
		if _, ok := next(draws, ended); !ok {
			t.Fatal("the lens drew nothing")
		}
		if c.row != "" {
			press(outline.Key{Node: c.row})
			next(draws, ended)
		}
		for _, k := range strings.Fields(c.keys) {
			press(outline.Key{Name: k})
		}
		got, word := "", ""
		if c.word != "" {
			d, _ := next(draws, ended)
			word = d.Status
		}
		settle(func() bool {
			b, _ := os.ReadFile(ran)
			got = string(b)
			return got == c.ran
		})
		if got != c.ran || word != c.word {
			t.Errorf("%s %s %s: ran %q, %q; want %q, %q", c.lens,
				c.row, c.keys, got, word, c.ran, c.word)
		}
	}
}

// TestLensKinds: a thing is read by its kind's reader, and a folder whole,
// level by level, until the megabyte runs out and the rest waits.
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
  line exec ol -s   term/show:2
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
		_, draws, ended := lens(t, home, dir, "render", "-s")
		d, _ := next(draws, ended)
		same(t, c.at, seen(d, dir), c.want)
	}
}

// TestLensMany: a folder of many unread entries, as a buildout's Python
// files are, stops at the entry whose path spends the megabyte.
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
	_, draws, ended := lens(t, home, dir, "render", "-s")
	d, _ := next(draws, ended)
	got := strings.Join(d.State, " ") + ": " + d.Status
	want := fmt.Sprintf("render %d: a folder, by its entries: over a"+
		" megabyte, read to %s", n-1, at(n-1))
	same(t, "status", got, want)
}

// TestLensFolder: a folder's tree follows its files, saved and unsaved,
// and a move in it is said to no one, for fm is a folder's outline.
func TestLensFolder(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	folder := filepath.Join(dir, "view")
	plant(t, folder, view)
	put(home, "cur", folder+"\n")
	press, draws, ended := lens(t, home, dir, "-s")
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

// TestLensDrawsOnce: a key on a row draws once, though the lens's own
// write to cur wakes it.
func TestLensDrawsOnce(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	file := filepath.Join(dir, "note")
	put(home, "cur", file+":1\n")
	press, draws, ended := lens(t, home, dir, "-f", "render", "-s")
	if _, ok := next(draws, ended); !ok {
		t.Fatal("the lens drew nothing")
	}
	press(focus)
	press(outline.Key{Node: outline.At(file, 3)})
	if n := quiet(draws); n != 1 {
		t.Errorf("a key on a row drew %d times, not once", n)
	}
}

// TestLensNewer: a folder's tree is made again only when something in it
// is newer: a note changed under its old stamp is not read again, one
// stamped now is, and so is a file made.
func TestLensNewer(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{
		"a": "alpha: a note\n\nOne part\n  its text\n"})
	a, old := filepath.Join(dir, "a"), time.Now().Add(-time.Hour)
	os.Chtimes(a, old, old)
	os.Chtimes(dir, old, old)
	put(home, "cur", dir+"\n")
	_, draws, ended := lens(t, home, dir, "-f", "-s")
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

// repo is the case as git holds it changed, doc/design/view in small, a
// repository, sys: note, the note, its line 5 a word longer and left
// unstaged; program, the data, the cursor and the selection now, and
// staged; view, made and left untracked. Each is stamped an hour old, as
// a change made a while ago is, so that git reads none of them racily,
// writing its index as it reads; and the top and git's folder, and what
// git's holds, a minute after, as git left them a while ago, so that a
// wake finds nothing newer than the lens's first read (stale). Its top.
func repo(t *testing.T, dir string) string {
	t.Helper()
	top := filepath.Join(dir, "sys")
	plant(t, top, map[string]string{"note": note,
		"program": "the data and the cursor\n"})
	committed(t, top)
	copied := strings.Replace(note, "draw, ask", "draw, ask, copy", 1)
	plant(t, top, map[string]string{"note": copied,
		"program": "the data, the cursor and the selection\n",
		"view":    "how it shows\n"})
	old := time.Now().Add(-time.Hour)
	for _, f := range []string{"note", "program", "view"} {
		os.Chtimes(filepath.Join(top, f), old, old)
	}
	git(t, top, "", "add", "program")
	later, own := old.Add(time.Minute), filepath.Join(top, ".git")
	es, _ := os.ReadDir(own)
	for _, e := range es {
		os.Chtimes(filepath.Join(own, e.Name()), later, later)
	}
	os.Chtimes(own, later, later)
	os.Chtimes(top, later, later)
	return top
}

// once makes every commit by one name at one time, the tests' and the
// lens's, whatever the person's git config says, so that a commit's hash
// is the same in every run.
func once(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, v := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+v+"_NAME", "t")
		t.Setenv("GIT_"+v+"_EMAIL", "t@t")
		t.Setenv("GIT_"+v+"_DATE", "2026-12-13T00:00:00Z")
	}
}

// history is the case as git holds it over time, repo's changes made
// commits: in sys, the folder, note and program; on a branch, copy, note's
// line 5 a word longer; on main, program's selection, which origin holds;
// and copy merged into main, which origin does not. Its top.
func history(t *testing.T, dir string) string {
	t.Helper()
	once(t)
	top, origin := filepath.Join(dir, "sys"), filepath.Join(dir, "origin")
	plant(t, top, map[string]string{"note": note,
		"program": "the data and the cursor\n"})
	git(t, top, "", "init", "-q", "-b", "main")
	git(t, top, "", "add", ".")
	git(t, top, "", "commit", "-qm", "the folder")
	git(t, top, "", "checkout", "-qb", "copy")
	plant(t, top, map[string]string{"note": strings.Replace(note,
		"draw, ask", "draw, ask, copy", 1)})
	git(t, top, "", "commit", "-qam", "note: copy")
	git(t, top, "", "checkout", "-q", "main")
	plant(t, top, map[string]string{
		"program": "the data, the cursor and the selection\n"})
	git(t, top, "", "commit", "-qam", "program: the selection")
	git(t, dir, "", "init", "-q", "--bare", origin)
	git(t, top, "", "remote", "add", "origin", origin)
	git(t, top, "", "push", "-q", "-u", "origin", "main")
	git(t, top, "", "merge", "-q", "--no-ff", "-m", "merge: copy",
		"copy")
	return top
}

// TestLensDiff: the diff is the changes git holds in the repository cur is
// in, as magit's status has them: its sections, a file each here, a
// hunk's head the declaration it is in, the cursor starting on cur's
// file. Every row holds the cursor; one that names a place, a file or a
// line added or kept, says it to cur, and a hunk's head or a line removed
// says nothing. It diffs the files as saved, and says so while ed holds
// one unsaved. A move reads git none, the eye's that says cur neither, nor
// another window's cur, written in the state folder every window shares.
func TestLensDiff(t *testing.T) {
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	home, dir := t.TempDir(), t.TempDir()
	top := repo(t, dir)
	file := filepath.Join(top, "note")
	put(home, "cur", file+"\n")
	put(home, "text", note)
	put(home, "unsaved", file+"\n")
	// a git that counts its runs
	bin := t.TempDir()
	runs := stubs(t, bin, "git=git-counted")
	t.Setenv("REAL_GIT", real)
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	ran := func() int {
		b, _ := os.ReadFile(runs)
		return strings.Count(string(b), "\n")
	}
	press, draws, ended := lens(t, home, dir, "-f", "diff", "-s")
	diff := `outline sys
  section untracked   untracked
    file ? view   sys/view
  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note ▪ ◂
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2 ▪
        same     sys/note:2 ▪
        same  Messages   sys/note:3 ▪
        same    plain data, a line each   sys/note:4 ▪
        del -  to the view  draw, ask   unstaged#sys/note@2.4 ▪
        add +  to the view  draw, ask, copy   sys/note:5 ▪
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
        del -the data and the cursor   staged#sys/program@1.1
        add +the data, the cursor and the selection   sys/program:1
diff +2 −2: the repository's changes, as git says them, of the file as saved
cur: sys/note
`
	if d, _ := next(draws, ended); seen(d, dir)+cur(home, dir) != diff {
		t.Fatalf("got\n%s\nwant\n%s", seen(d, dir)+cur(home, dir),
			diff)
	}
	// on is the row the cursor is on, as seen says it, lit with the part
	// it is in, and cur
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
	hunk, del := "unstaged#"+file+"@2", "unstaged#"+file+"@2.4"
	was := ran()
	for i, s := range []step{
		{move(hunk), "      hunk view: a program and its view  +1 −1" +
			"   unstaged#sys/note@2 ▪ ◂\ncur: sys/note\n"},
		{move(del), "        del -  to the view  draw, ask" +
			"   unstaged#sys/note@2.4 ▪ ◂\ncur: sys/note\n"},
		{move(outline.At(file, 5)), "        add +  to the view" +
			"  draw, ask, copy   sys/note:5 ▪ ◂\ncur: sys/note\n"},
		{key(press, focus, outline.Key{Node: outline.At(file, 4)}),
			"        same    plain data, a line each" +
				"   sys/note:4 ▪ ◂\ncur: sys/note:4\n"},
		{move(filepath.Join(top, "program")),
			"    file M program  +1 −1   sys/program ▪ ◂\n" +
				"cur: sys/program\n"},
		{move(del), "        del -  to the view  draw, ask" +
			"   unstaged#sys/note@2.4 ▪ ◂\ncur: sys/program\n"},
	} {
		s.do()
		d, _ := next(draws, ended)
		if got := on(d); got != s.want {
			t.Fatalf("step %d: got\n%s\nwant\n%s", i, got, s.want)
		}
		if n := quiet(draws); n != 0 {
			t.Errorf("step %d: drawn %d times more", i, n)
		}
	}
	other := filepath.Join(home, ".local/state/sys/cur/@2") // a window's
	os.WriteFile(other, []byte(file+":5\n"), 0o644)
	quiet(draws)
	if n := ran() - was; n != 0 {
		t.Errorf("six moves and another window's cur ran git %d times",
			n)
	}
}

// folds is the lines a view draws its rows on, its head and its foot let
// go, as one text, a newline first.
func folds(v *sysview.Term) string {
	lines := v.Lines()
	var out []string
	for _, l := range lines[3 : len(lines)-2] {
		s := ""
		for _, r := range l {
			s += r.Text
		}
		out = append(out, strings.TrimRight(s, " "))
	}
	return "\n" + strings.TrimRight(strings.Join(out, "\n"), "\n") + "\n"
}

// TestLensFold: the diff folds as the render does, in sys/view: as it
// starts, every part shown, each line as it is written; h folds the
// cursor's part, then goes up and folds the one it is under, each saying
// at its right what it holds; and l shows the cursor's part more, a
// section its files, a file its hunks, a hunk its lines.
func TestLensFold(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	put(home, "cur", filepath.Join(repo(t, dir), "note")+"\n")
	_, draws, ended := lens(t, home, dir, "diff", "-s")
	d, _ := next(draws, ended)
	v := sysview.New(nil, "")
	v.In(0, 0, 58, 36)
	v.Draw(&d.Tree, "", nil)
	// the sections the keys leave whole, as the diff starts
	untracked := "\n  ▾ untracked\n      ? view\n"
	staged := "\n  ▾ staged  +1 −1\n    ▾ M program  +1 −1\n" +
		"      ▾ line 1  +1 −1\n          -the data and the cursor\n" +
		"          +the data, the cursor and the selection\n"
	for _, c := range []struct{ keys, want string }{
		{"", untracked + `
  ▾ unstaged  +1 −1
▌   ▾ M note  +1 −1
      ▾ view: a program and its view  +1 −1

           Messages
             plain data, a line each
          -  to the view  draw, ask
          +  to the view  draw, ask, copy
` + staged},
		{"jh", untracked + `
  ▾ unstaged  +1 −1
    ▾ M note  +1 −1
▌     ▸ view: a program and its view  +1 −1       5 lines
` + staged},
		{"hh", untracked + `
▌ ▸ unstaged  +1 −1                                1 file
` + staged},
		{"l", untracked + `
▌ ▾ unstaged  +1 −1
    ▸ M note  +1 −1                                1 hunk
` + staged},
		{"jl", untracked + `
  ▾ unstaged  +1 −1
▌   ▾ M note  +1 −1
      ▸ view: a program and its view  +1 −1       5 lines
` + staged},
		{"jl", untracked + `
  ▾ unstaged  +1 −1
    ▾ M note  +1 −1
▌     ▾ view: a program and its view  +1 −1

           Messages
             plain data, a line each
          -  to the view  draw, ask
          +  to the view  draw, ask, copy
` + staged},
	} {
		for _, k := range c.keys {
			v.Handle(tty.Key{Rune: k})
		}
		same(t, fmt.Sprintf("%q", c.keys), folds(v), c.want)
	}
}

// TestLensStage: s stages the hunk the cursor is in, and u unstages it, as
// git apply --cached does, the cursor keeping its place: on the row that
// took the hunk's, and not on the hunk, gone to the other section; s on
// what is staged says so; and d says what it would discard, which d again
// discards, another key taking it back, and a change to the hunk saved
// since d said it refusing it; and an untracked file named as a pattern
// would be, vie*, alone, view beside it kept; and s on a section stages
// each file in it. A person's diff.context=0, whose hunks git apply
// refuses, changes none of it.
func TestLensStage(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	config := filepath.Join(t.TempDir(), "config")
	plant(t, filepath.Dir(config),
		map[string]string{"config": "[diff]\n\tcontext = 0\n"})
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	top := repo(t, dir)
	file := filepath.Join(top, "note")
	put(home, "cur", file+"\n")
	press, draws, ended := lens(t, home, dir, "diff", "-s")
	look := func(d drawn) string { return parts(d, dir) }
	s, u, d := outline.Key{Name: "s"}, outline.Key{Name: "u"},
		outline.Key{Name: "d"}
	// saved is a row added to note's hunk on disk once d has said it, the
	// hunk starting where it did
	saved := func() {
		plant(t, top, map[string]string{"note": strings.Replace(note,
			"draw, ask", "draw, ask, copy", 1) +
			"  to the program  key\n"})
	}
	// drafted leaves a draft untracked beside view, named as a pattern
	// would be that names view too
	draft := filepath.Join(top, "vie*")
	drafted := func() {
		plant(t, top, map[string]string{"vie*": "a draft"})
	}
	said := `  section untracked   untracked
    file ? view   sys/view
  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2 ▪
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
diff +2 −2: the hunk at note:2 — d again to discard
`
	walk(t, last(draws, ended, look), []step{
		{key(press, outline.Key{Node: outline.At(file, 5)}, s),
			`  section untracked   untracked
    file ? view   sys/view
  section staged  +2 −2   staged ▪ ◂
    file M note  +1 −1   sys/note ▪
      hunk view: a program and its view  +1 −1   staged#sys/note@2 ▪
    file M program  +1 −1   sys/program ▪
      hunk line 1  +1 −1   staged#sys/program@1 ▪
diff +2 −2: the repository's changes, as git says them
`},
		{key(press, s), `  section untracked   untracked
    file ? view   sys/view
  section staged  +2 −2   staged ▪ ◂
    file M note  +1 −1   sys/note ▪
      hunk view: a program and its view  +1 −1   staged#sys/note@2 ▪
    file M program  +1 −1   sys/program ▪
      hunk line 1  +1 −1   staged#sys/program@1 ▪
diff +2 −2: staged already: u unstages it
`},
		{key(press, outline.Key{Node: "staged#" + file + "@2"}, u),
			`  section untracked   untracked
    file ? view   sys/view
  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program ▪ ◂
      hunk line 1  +1 −1   staged#sys/program@1 ▪
diff +2 −2: the repository's changes, as git says them
`},
		{key(press, outline.Key{Node: outline.At(file, 5)}, d), said},
		{key(press, outline.Key{Name: "R"}, d), said},
		{func() { saved(); press(d) },
			`  section untracked   untracked
    file ? view   sys/view
  section unstaged  +2 −1   unstaged
    file M note  +2 −1   sys/note
      hunk view: a program and its view  +2 −1   unstaged#sys/note@2 ▪
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
diff +3 −2: changed since it was read: R reads it again
`},
		{key(press, d, d),
			`  section untracked   untracked
    file ? view   sys/view
  section staged  +1 −1   staged ▪ ◂
    file M program  +1 −1   sys/program ▪
      hunk line 1  +1 −1   staged#sys/program@1 ▪
diff +1 −1: the repository's changes, as git says them
`},
		{drafted,
			`  section untracked   untracked
    file ? vie*   sys/vie*
    file ? view   sys/view
  section staged  +1 −1   staged ▪ ◂
    file M program  +1 −1   sys/program ▪
      hunk line 1  +1 −1   staged#sys/program@1 ▪
diff +1 −1: the repository's changes, as git says them
`},
		{key(press, outline.Key{Node: draft}, d, d),
			`  section untracked   untracked
    file ? view   sys/view ▪ ◂
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
diff +1 −1: the repository's changes, as git says them
`},
		{key(press, outline.Key{Node: "untracked"}, s),
			`  section staged  +2 −1   staged ▪ ◂
    file M program  +1 −1   sys/program ▪
      hunk line 1  +1 −1   staged#sys/program@1 ▪
    file A view  +1 −0   sys/view ▪
      hunk line 1  +1 −0   staged#sys/view@1 ▪
diff +2 −1: the repository's changes, as git says them
`},
	})
}

// TestLensSteps: C, A and P run git's steps in the panel, here through a
// spawn that runs them in place: C commits what is staged, the diff
// hearing git's folder, the commit unpushed; P pushes, plainly, while the
// branch is only ahead of its upstream, the diff hearing the remote's
// folder; A amends, and the two go apart; P then asks whether to force
// it, and forces it with lease; with nothing changed, A amends all the
// same, at the repository's top, though cur is a file in it; and E puts a
// hunk of two rows added in the editor, which drops program's, and stages
// the other, the hunk's file gone, but kept where git takes none of it, as
// with its index locked.
func TestLensSteps(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	top, origin := repo(t, dir), filepath.Join(dir, "origin")
	git(t, dir, "", "init", "-q", "--bare", origin)
	git(t, top, "", "remote", "add", "origin", origin)
	git(t, top, "", "push", "-q", "-u", "origin", "HEAD")
	file := filepath.Join(top, "note")
	put(home, "cur", file+"\n")
	// a spawn that runs its step in place, a choice that answers y, a
	// pause, each writing down what it was asked, and an editor that drops
	// program's row from a hunk, and writes the message, or keeps the one
	// there
	bin := t.TempDir()
	asked := stubs(t, bin, "spawn", "choice", "pause",
		"editor=editor-drop-program")
	sh, _ := filepath.Abs("../../../sh") // push, as this tree has it
	tmp := t.TempDir()                   // where E puts the hunk it edits
	t.Setenv("PATH", bin+":"+sh+":"+os.Getenv("PATH"))
	t.Setenv("GIT_EDITOR", "editor")
	t.Setenv("TMPDIR", tmp)
	once(t)
	press, draws, ended := lens(t, home, dir, "diff", "-s")
	// now is the diff's parts, and what git holds: the commits, newest
	// first, whether the upstream holds the last, what was asked, and how
	// many hunks E kept
	drew := last(draws, ended, func(d drawn) string {
		return parts(d, dir)
	})
	now := func() string {
		log := git(t, top, "", "log", "--format=%s")
		pushed := git(t, top, "", "rev-parse", "HEAD") ==
			git(t, origin, "", "rev-parse", "HEAD")
		b, _ := os.ReadFile(asked)
		said := cmp.Or(strings.TrimSpace(string(b)), "nothing")
		kept, _ := filepath.Glob(filepath.Join(tmp, "hunk*.diff"))
		return drew() + fmt.Sprintf("log: %s\npushed: %t\n"+
			"asked: %s\nkept: %d\n",
			strings.ReplaceAll(log, "\n", ", "), pushed,
			strings.ReplaceAll(said, "\n", ", "), len(kept))
	}
	k := func(name string) outline.Key { return outline.Key{Name: name} }
	hunk, grown := "unstaged#"+file+"@2", "unstaged#"+file+"@3"
	left := "unstaged#" + file + "@4" // what E left unstaged
	// added is two rows added to note as committed, grown their hunk
	added := func() {
		copied := strings.Replace(note, "draw, ask",
			"draw, ask, copy", 1)
		plant(t, top, map[string]string{"note": copied +
			"Who holds what\n" +
			"  program  the data and the cursor\n"})
	}
	// locked is git's index held, as a git running elsewhere holds it
	locked := func() {
		lock := filepath.Join(top, ".git", "index.lock")
		os.WriteFile(lock, nil, 0o644)
		key(press, outline.Key{Node: left}, k("E"))()
	}
	// untracked and unstaged are how the diff starts, view and note's
	// hunk
	untracked := `  section untracked   untracked
    file ? view   sys/view
`
	unstaged := untracked + `  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note ▪ ◂
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2 ▪
`
	word := ": the repository's changes, as git says them\n"
	// clean is the diff with nothing changed, view gone, after P
	clean := `  waits no change since the last commit   diff#1
diff` + word + `log: the selection, the folder
pushed: true
asked: force? Y,n y
kept: 0
`
	walk(t, now, []step{
		{key(press, k("C")), unstaged + `  section unpushed   unpushed
diff +1 −1` + word + `log: the selection, the folder
pushed: false
asked: nothing
kept: 0
`},
		{key(press, k("P")), unstaged + `diff +1 −1` + word +
			`log: the selection, the folder
pushed: true
asked: nothing
kept: 0
`},
		{key(press, outline.Key{Node: hunk}, k("s")),
			untracked + `  section staged  +1 −1   staged ▪ ◂
    file M note  +1 −1   sys/note ▪
      hunk view: a program and its view  +1 −1   staged#sys/note@2 ▪
diff +1 −1` + word + `log: the selection, the folder
pushed: true
asked: nothing
kept: 0
`},
		{key(press, k("A")), untracked + `  section unpushed   unpushed
diff 4` + word + `log: the selection, the folder
pushed: false
asked: nothing
kept: 0
`},
		{key(press, k("P")), untracked + `diff 2` + word +
			`log: the selection, the folder
pushed: true
asked: force? Y,n y
kept: 0
`},
		{func() { os.Remove(filepath.Join(top, "view")) }, clean},
		{key(press, k("A")), clean},
		{added, `  section unstaged  +2 −0   unstaged
    file M note  +2 −0   sys/note ▪ ◂
      hunk view: a program and its view  +2 −0   unstaged#sys/note@3 ▪
diff +2 −0` + word + `log: the selection, the folder
pushed: true
asked: force? Y,n y
kept: 0
`},
		{key(press, outline.Key{Node: grown}, k("E")),
			`  section unstaged  +1 −0   unstaged
    file M note  +1 −0   sys/note ▪ ◂
      hunk Messages  +1 −0   unstaged#sys/note@4 ▪
  section staged  +1 −0   staged
    file M note  +1 −0   staged#sys/note
      hunk view: a program and its view  +1 −0   staged#sys/note@3
diff +2 −0` + word + `log: the selection, the folder
pushed: true
asked: force? Y,n y
kept: 0
`},
		{locked, `  section unstaged  +1 −0   unstaged
    file M note  +1 −0   sys/note
      hunk Messages  +1 −0   unstaged#sys/note@4 ▪ ◂
  section staged  +1 −0   staged
    file M note  +1 −0   staged#sys/note
      hunk view: a program and its view  +1 −0   staged#sys/note@3
diff +2 −0` + word + `log: the selection, the folder
pushed: true
asked: force? Y,n y, pause
kept: 1
`},
	})
}

// TestLensNoPanel: where no spawn is found to open the panel, C and E say
// so, and E keeps no file of the hunk it would have edited.
func TestLensNoPanel(t *testing.T) {
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(repo(t, dir), "note")
	put(home, "cur", file+"\n")
	// a path that holds git alone
	bin, tmp := t.TempDir(), t.TempDir()
	os.Symlink(real, filepath.Join(bin, "git"))
	t.Setenv("PATH", bin)
	t.Setenv("TMPDIR", tmp)
	press, draws, ended := lens(t, home, dir, "diff", "-s")
	// now is the diff's parts, and how many hunks E kept
	drew := last(draws, ended, func(d drawn) string {
		return parts(d, dir)
	})
	now := func() string {
		kept, _ := filepath.Glob(filepath.Join(tmp, "hunk*.diff"))
		return fmt.Sprintf("%skept: %d\n", drew(), len(kept))
	}
	none := `exec: "spawn": executable file not found in $PATH
kept: 0
`
	walk(t, now, []step{
		{key(press, outline.Key{Name: "C"}),
			`  section untracked   untracked
    file ? view   sys/view
  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note ▪ ◂
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2 ▪
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
diff +2 −2: ` + none},
		{key(press, outline.Key{Node: "unstaged#" + file + "@2"},
			outline.Key{Name: "E"}),
			`  section untracked   untracked
    file ? view   sys/view
  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2 ▪ ◂
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
diff +2 −2: ` + none},
	})
}

// TestLensUnpushed: the diff's unpushed is the commits HEAD has that the
// branch it pushes to has not, what P pushes, as the log names them, a
// row each, a merge and the commit it brought; s on one says why it
// stages nothing.
func TestLensUnpushed(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	top := history(t, dir)
	put(home, "cur", top+"\n")
	press, draws, ended := lens(t, home, dir, "diff", "-s")
	look := func(d drawn) string { return "\n" + seen(d, dir) }
	copied := outline.Key{Node: "e3ceac1"}
	walk(t, last(draws, ended, look), []step{
		{func() {}, `
outline sys
  section unpushed   unpushed
    commit b331438 (HEAD -> main) merge: copy   b331438
    commit e3ceac1 (copy) note: copy   e3ceac1
diff 3: the repository's changes, as git says them
`},
		{key(press, copied, outline.Key{Name: "s"}), `
outline sys
  section unpushed   unpushed
    commit b331438 (HEAD -> main) merge: copy   b331438
    commit e3ceac1 (copy) note: copy   e3ceac1 ◂
diff 3: a commit is not the index: s and u stage what is not committed
`},
	})
}

// TestLensUnmerged: a merge whose note both sides changed leaves note in
// conflict, unmerged, a row by its name before staged, as git status lists
// it turned over, holding no line, and the file the merge took whole
// staged; ed resolves it, and s marks it so, as git add does, its row
// going staged.
func TestLensUnmerged(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	top := history(t, dir)
	file := filepath.Join(top, "note")
	// main as it was before copy came, its note changed as copy's was, but
	// otherwise, merged into copy: note in conflict, main's program taken
	git(t, top, "", "reset", "-q", "--hard", "HEAD^")
	plant(t, top, map[string]string{"note": strings.Replace(note,
		"draw, ask", "draw, ask, key", 1)})
	git(t, top, "", "commit", "-qam", "note: key")
	git(t, top, "", "checkout", "-q", "copy")
	git(t, top, "", "merge", "-q", "main")
	put(home, "cur", file+"\n")
	press, draws, ended := lens(t, home, dir, "diff", "-s")
	look := func(d drawn) string { return parts(d, dir) }
	walk(t, last(draws, ended, look), []step{
		{func() {}, `  section unmerged   unmerged
    file U note   sys/note ▪ ◂
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
diff +1 −1: the repository's changes, as git says them
`},
		{key(press, outline.Key{Node: file}, outline.Key{Name: "s"}),
			`  section staged  +5 −1   staged ▪ ◂
    file M note  +4 −0   sys/note ▪
      hunk view: a program and its view  +4 −0   staged#sys/note@2 ▪
    file M program  +1 −1   sys/program ▪
      hunk line 1  +1 −1   staged#sys/program@1 ▪
diff +5 −1: the repository's changes, as git says them
`},
	})
}

// TestLensWorktree: in a worktree of sys, whose .git is a file, the diff
// follows the folders git names, a worktree's own among them, where its
// index is, so a git add there and a commit are heard with no key.
func TestLensWorktree(t *testing.T) {
	once(t)
	home, dir := t.TempDir(), t.TempDir()
	wt := filepath.Join(dir, "wt")
	git(t, repo(t, dir), "", "worktree", "add", "-q", "--detach", wt)
	plant(t, wt, map[string]string{"note": strings.Replace(note,
		"draw, ask", "draw, ask, copy", 1)})
	put(home, "cur", filepath.Join(wt, "note")+"\n")
	_, draws, ended := lens(t, home, dir, "diff", "-s")
	look := func(d drawn) string { return parts(d, dir) }
	walk(t, last(draws, ended, look), []step{
		{func() {}, `  section unstaged  +1 −1   unstaged
    file M note  +1 −1   wt/note ▪ ◂
      hunk view: a program and its view  +1 −1   unstaged#wt/note@2 ▪
diff +1 −1: the repository's changes, as git says them
`},
		{func() { git(t, wt, "", "add", "note") },
			`  section staged  +1 −1   staged
    file M note  +1 −1   wt/note ▪ ◂
      hunk view: a program and its view  +1 −1   staged#wt/note@2 ▪
diff +1 −1: the repository's changes, as git says them
`},
		{func() { git(t, wt, "", "commit", "-qm", "note: copy") },
			`  waits no change since the last commit   diff#1
diff: the repository's changes, as git says them
`},
	})
}

// TestLensFirst: before the first commit, u unstages a file, as git reset
// does, where git restore --staged has no commit to put it back from.
func TestLensFirst(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	top := filepath.Join(dir, "sys")
	plant(t, top, map[string]string{"note": note})
	git(t, top, "", "init", "-q")
	git(t, top, "", "add", "note")
	file := filepath.Join(top, "note")
	put(home, "cur", file+"\n")
	press, draws, ended := lens(t, home, dir, "diff", "-s")
	look := func(d drawn) string { return parts(d, dir) }
	walk(t, last(draws, ended, look), []step{
		{func() {}, `  section staged  +5 −0   staged
    file A note  +5 −0   sys/note ▪ ◂
      hunk line 1  +5 −0   staged#sys/note@1 ▪
diff +5 −0: the repository's changes, as git says them
`},
		{key(press, outline.Key{Node: file}, outline.Key{Name: "u"}),
			`  section untracked   untracked ▪ ◂
    file ? note   sys/note ▪
diff 2: the repository's changes, as git says them
`},
	})
}

// TestLensMode: s stages a hunk of a file whose mode changed too, but not
// its mode, which is no hunk's, as git add -p asks of the two apart.
func TestLensMode(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(repo(t, dir), "note")
	if err := os.Chmod(file, 0o755); err != nil {
		t.Fatal(err)
	}
	put(home, "cur", file+"\n")
	press, draws, ended := lens(t, home, dir, "diff", "-s")
	look := func(d drawn) string { return parts(d, dir) }
	walk(t, last(draws, ended, look), []step{
		{key(press, outline.Key{Node: outline.At(file, 5)},
			outline.Key{Name: "s"}),
			`  section untracked   untracked
    file ? view   sys/view
  section unstaged   unstaged
    file M note   sys/note ▪
  section staged  +2 −2   staged
    file M note  +1 −1   staged#sys/note
      hunk view: a program and its view  +1 −1   staged#sys/note@2
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
diff +2 −2: the repository's changes, as git says them
`},
	})
}

// TestLensSubmodule: a submodule moved is a file whose hunk names the
// commit it is at, whatever a person's diff.submodule says: its log, which
// names no file, would leave it out.
func TestLensSubmodule(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	config := filepath.Join(t.TempDir(), "config")
	plant(t, filepath.Dir(config),
		map[string]string{"config": "[diff]\n\tsubmodule = log\n"})
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	top := repo(t, dir)
	// a submodule at a commit, staged, and its folder, which git leaves
	// empty till it is cloned
	sub := "160000," + strings.Repeat("1", 40) + ",sub"
	git(t, top, "", "update-index", "--add", "--cacheinfo", sub)
	os.Mkdir(filepath.Join(top, "sub"), 0o755)
	put(home, "cur", top+"\n")
	_, draws, ended := lens(t, home, dir, "diff", "-s")
	look := func(d drawn) string { return parts(d, dir) }
	walk(t, last(draws, ended, look), []step{
		{func() {}, `  section untracked   untracked
    file ? view   sys/view
  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2
  section staged  +2 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
    file A sub  +1 −0   sys/sub
      hunk line 1  +1 −0   staged#sys/sub@1
diff +3 −2: the repository's changes, as git says them
`},
	})
}

// TestLensLit: the diff lights what its acts would take on the cursor's
// row, Sel, as fm lights its selected files: on a file, its rows; on a
// line, its hunk's rows and only those; on a section, its rows. Down a
// pipe, where a cursor moved alone comes as the cursor, the light moved
// comes as the tree whole.
func TestLensLit(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	file := filepath.Join(repo(t, dir), "note")
	put(home, "cur", file+"\n")
	press, draws, ended := lens(t, home, dir, "diff", "-s")
	look := func(d drawn) string { return parts(d, dir) }
	move := func(id string) func() {
		return key(press, outline.Key{Node: id})
	}
	walk(t, last(draws, ended, look), []step{
		{func() {}, `  section untracked   untracked
    file ? view   sys/view
  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note ▪ ◂
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2 ▪
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
diff +2 −2: the repository's changes, as git says them
`},
		{move(outline.At(file, 5)), `  section untracked   untracked
    file ? view   sys/view
  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2 ▪
  section staged  +1 −1   staged
    file M program  +1 −1   sys/program
      hunk line 1  +1 −1   staged#sys/program@1
diff +2 −2: the repository's changes, as git says them
`},
		{move("staged"), `  section untracked   untracked
    file ? view   sys/view
  section unstaged  +1 −1   unstaged
    file M note  +1 −1   sys/note
      hunk view: a program and its view  +1 −1   unstaged#sys/note@2
  section staged  +1 −1   staged ▪ ◂
    file M program  +1 −1   sys/program ▪
      hunk line 1  +1 −1   staged#sys/program@1 ▪
diff +2 −2: the repository's changes, as git says them
`},
	})
}

// TestLensLog: the log is the commits of the repository cur is in, as git
// log has them, a row each, as the diff's unpushed are: on its top, a
// graph, a lane a branch, HEAD, origin and main named on their commits, a
// merge's second lane joining where its branch went apart; on a file,
// only the commits that touched it, one lane.
func TestLensLog(t *testing.T) {
	dir := t.TempDir()
	history(t, dir)
	// commits is a draw's commits and its status line, as one text, a
	// newline first
	commits := func(d drawn) string {
		return "\n" + strings.SplitN(seen(d, dir), "\n", 2)[1]
	}
	for _, c := range []struct{ at, want string }{
		{"sys", `
  commit ●─╮ b331438 (HEAD -> main) merge: copy   b331438
  commit │ ● e3ceac1 (copy) note: copy   e3ceac1
  commit ● │ b991e17 (origin/main) program: the selection   b991e17
  commit ●─╯ c5cc061 the folder   c5cc061
log 4: the repository's commits, as git says them
`},
		{"sys/note", `
  commit ● e3ceac1 (copy) note: copy   e3ceac1
  commit ● c5cc061 the folder   c5cc061
log 2: the commits that touched it, as git says them
`},
	} {
		home := t.TempDir()
		put(home, "cur", filepath.Join(dir, c.at)+"\n")
		_, draws, ended := lens(t, home, dir, "log", "-s")
		d, _ := next(draws, ended)
		same(t, c.at, commits(d), c.want)
	}
}

// TestLensLogSteps: in the log C, A and P run git's steps in the panel, as
// in the diff, through the spawn that runs them in place, and the log
// hears git's folders: C's commit shows at once, P moves origin to it, A's
// amend parts HEAD from origin, a lane each, and P, forcing it, joins them
// again. enter shows the commit the cursor is on with git show, a right
// click's too, and in the log of a file that file's change alone.
func TestLensLogSteps(t *testing.T) {
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	once(t)
	home, dir := t.TempDir(), t.TempDir()
	top, origin := repo(t, dir), filepath.Join(dir, "origin")
	git(t, top, "", "branch", "-M", "main")
	git(t, dir, "", "init", "-q", "--bare", origin)
	git(t, top, "", "remote", "add", "origin", origin)
	git(t, top, "", "push", "-q", "-u", "origin", "main")
	put(home, "cur", top+"\n")
	// the diff's stand-ins: a spawn that runs its step in place, a choice
	// that answers y, a pause, each writing down what it was asked, and
	// an editor that writes the message, or keeps the one there; and a git
	// that writes down what it is asked to show
	bin := t.TempDir()
	asked := stubs(t, bin, "spawn", "choice", "pause",
		"editor=editor-keep-message", "git=git-show-asked")
	t.Setenv("REAL_GIT", real)
	sh, _ := filepath.Abs("../../../sh") // push, as this tree has it
	t.Setenv("PATH", bin+":"+sh+":"+os.Getenv("PATH"))
	t.Setenv("GIT_EDITOR", "editor")
	press, draws, ended := lens(t, home, dir, "log", "-s")
	// now is the log's commits and its status line, as it last drew
	// them, and what was asked, as one text, a newline first
	commits := last(draws, ended, func(d drawn) string {
		out := "\n"
		for _, c := range d.Tree.Kids {
			out += c.Text + "\n"
		}
		state := strings.Join(d.State, " ")
		return out + state + ": " + d.Status + "\n"
	})
	now := func() string {
		b, _ := os.ReadFile(asked)
		said := cmp.Or(strings.TrimSpace(string(b)), "nothing")
		return commits() + "asked: " +
			strings.ReplaceAll(said, "\n", ", ") + "\n"
	}
	k := func(name string) outline.Key { return outline.Key{Name: name} }
	staged := func() {
		git(t, top, "", "add", "note")
		press(k("A"))
	}
	// noted is enter in the log of note, a lens of its own, on its first
	// commit
	noted := func() {
		home := t.TempDir()
		put(home, "cur", filepath.Join(top, "note")+"\n")
		press, draws, ended := lens(t, home, dir, "log", "-s")
		next(draws, ended)
		press(k("ENTER"))
	}
	walk(t, now, []step{
		{func() {}, `
● c5cc061 (HEAD -> main, origin/main) the folder
log 1: the repository's commits, as git says them
asked: nothing
`},
		{key(press, k("C")), `
● b810240 (HEAD -> main) the selection
● c5cc061 (origin/main) the folder
log 2: the repository's commits, as git says them
asked: nothing
`},
		{key(press, k("ENTER")), `
● b810240 (HEAD -> main) the selection
● c5cc061 (origin/main) the folder
log 2: the repository's commits, as git says them
asked: git show b810240
`},
		{key(press, outline.Key{Name: "ENTER", Node: "c5cc061"}), `
● b810240 (HEAD -> main) the selection
● c5cc061 (origin/main) the folder
log 2: the repository's commits, as git says them
asked: git show b810240, git show c5cc061
`},
		{key(press, k("P")), `
● b810240 (HEAD -> main, origin/main) the selection
● c5cc061 the folder
log 2: the repository's commits, as git says them
asked: git show b810240, git show c5cc061
`},
		{staged, `
● 66d25d3 (HEAD -> main) the selection
│ ● b810240 (origin/main) the selection
●─╯ c5cc061 the folder
log 3: the repository's commits, as git says them
asked: git show b810240, git show c5cc061
`},
		{key(press, k("P")), `
● 66d25d3 (HEAD -> main, origin/main) the selection
● c5cc061 the folder
log 2: the repository's commits, as git says them
asked: git show b810240, git show c5cc061, force? Y,n y
`},
		{noted, `
● 66d25d3 (HEAD -> main, origin/main) the selection
● c5cc061 the folder
log 2: the repository's commits, as git says them
asked: git show b810240, git show c5cc061, force? Y,n y, git show` +
			` 66d25d3 -- note
`},
	})
}

// TestLensLogMost: the log reads the newest commits alone, as many as
// most, 300, and its word says so: here a history of 301 commits.
func TestLensLogMost(t *testing.T) {
	once(t)
	home, dir := t.TempDir(), t.TempDir()
	top := filepath.Join(dir, "sys")
	var b strings.Builder // the history, as git fast-import takes it
	for i := 1; i <= 301; i++ {
		b.WriteString("commit refs/heads/main\n" +
			"committer t <t@t> 1765584000 +0000\ndata 1\nc\n")
	}
	git(t, dir, "", "init", "-q", "-b", "main", top)
	git(t, top, b.String(), "fast-import", "--quiet")
	git(t, top, "", "checkout", "-q", "main")
	put(home, "cur", top+"\n")
	_, draws, ended := lens(t, home, dir, "log", "-s")
	d, _ := next(draws, ended)
	got := strings.Join(d.State, " ") + ": " + d.Status
	want := "log 300: the repository's newest 300 commits, as git says" +
		" them"
	same(t, "status", got, want)
}

// withC puts this tree's c on the path, behind dirs, and skips without 9.
func withC(t *testing.T, dirs ...string) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9")
	}
	sh, _ := filepath.Abs("../../../sh") // c, as this tree has it
	t.Setenv("PATH", strings.Join(append(dirs, sh, os.Getenv("PATH")),
		":"))
}

// TestLensObject: the object lens shows the object, then its verbs.
func TestLensObject(t *testing.T) {
	withC(t)
	dir := t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	for _, c := range []struct{ at, want string }{
		{"note:4", lines(
			"note:4",
			"  line note:4 [line]   note:4 ◂",
			"  item open [o]   object#o",
			"  item edit [e]   object#e",
			"  item render [r]   object#r",
			"  item diff [v]   object#v",
			"  item log [l]   object#l",
			"  item paste [p]   object#p",
			"  item copy [c]   object#c",
			"  item rename [m *]   object#m",
			"  item delete [d *]   object#d",
			"  item type a verb   object#verb",
			"object 11: its verbs, as c says them")},
		{"gone", lines(
			"gone",
			"  waits c knows no kind of it   object#1",
			"object: its verbs, as c says them")},
	} {
		home := t.TempDir()
		put(home, "cur", filepath.Join(dir, c.at)+"\n")
		_, draws, ended := lens(t, home, dir, "object", "-s")
		d, _ := next(draws, ended)
		same(t, c.at, strings.TrimSuffix(seen(d, dir), "\n"), c.want)
	}
}

// TestLensObjectWord: a word that is no place, a url or a commit, is the
// object as it came, not a path under the folder.
func TestLensObjectWord(t *testing.T) {
	withC(t)
	dir := t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	committed(t, dir)
	for _, c := range []struct{ at, want string }{
		{"https://example.org", lines(
			"https://example.org",
			"  url https://example.org [url]" +
				"   https://example.org ◂",
			"  item open [o]   object#o",
			"  item paste [p]   object#p",
			"  item copy [c]   object#c",
			"  item type a verb   object#verb",
			"object 5: its verbs, as c says them")},
		{"HEAD", lines(
			"HEAD",
			"  commit HEAD [commit]   HEAD ◂",
			"  item show [s]   object#s",
			"  item paste [p]   object#p",
			"  item copy [c]   object#c",
			"  item checkout [k *]   object#k",
			"  item cherry-pick [h *]   object#h",
			"  item type a verb   object#verb",
			"object 7: its verbs, as c says them")},
	} {
		home := t.TempDir()
		_, draws, ended := lens(t, home, dir, "object", "-s", c.at)
		d, _ := next(draws, ended)
		same(t, c.at, strings.TrimSuffix(seen(d, dir), "\n"), c.want)
	}
}

// bed is a note's line, with a p, a typed verb and a pause that write down
// what they are asked.
type bed struct{ dir, file, ran string }

// pickbed is a bed in a folder of its own, and c as this tree has it.
func pickbed(t *testing.T) bed {
	bin := t.TempDir()
	ran := stubs(t, bin, "p", "typed", "pause", "spawn=spawn-typed")
	withC(t, bin)
	dir := t.TempDir()
	plant(t, dir, map[string]string{"note": note})
	return bed{dir, filepath.Join(dir, "note"), ran}
}

// pressed opens the lens on the line, presses a row and keys, and gives what
// they did: what was run, else what the status line says.
func (b bed) pressed(t *testing.T, row, keys string) func() string {
	os.Remove(b.ran)
	home := t.TempDir()
	put(home, "cur", b.file+":4\n")
	press, draws, ended := lens(t, home, b.dir, "object", "-s")
	said := last(draws, ended, func(d drawn) string { return d.Status })
	if !settle(func() bool { return said() != "nothing drawn" }) {
		t.Fatal("the lens drew nothing")
	}
	press(outline.Key{Node: row})
	for _, k := range strings.Fields(keys) {
		press(outline.Key{Name: k})
	}
	return func() string {
		r, _ := os.ReadFile(b.ran)
		if len(r) == 0 {
			return said()
		}
		ran := strings.ReplaceAll(string(r), b.dir+"/", "")
		return strings.TrimSuffix(ran, "\n")
	}
}

// TestLensPick: enter on a verb hands p its key, on the object, p looks.
func TestLensPick(t *testing.T) {
	b := pickbed(t)
	for _, c := range []struct{ row, want string }{
		{"object#e", "p -v e note:4"},
		{b.file + ":4", "p note:4"},
	} {
		did := b.pressed(t, c.row, "ENTER")
		same(t, c.row, holds(did, c.want), c.want)
	}
}

// TestLensAsk: a * verb asks on enter, runs on a second, esc takes it back.
func TestLensAsk(t *testing.T) {
	b := pickbed(t)
	asks := "note — enter again to delete"
	for _, c := range []struct{ keys, want string }{
		{"ENTER", asks},
		{"ENTER ENTER", "p -v d note:4"},
		{"ENTER ESC ENTER", asks},
	} {
		did := b.pressed(t, "object#d", c.keys)
		same(t, c.keys, holds(did, c.want), c.want)
	}
}

// TestLensTurn: enter on a look's row turns the lens to it, in place, outside
// a frame.
func TestLensTurn(t *testing.T) {
	b := pickbed(t)
	for _, c := range []struct{ row, want string }{
		{"object#r", "render"},
		{"object#v", "diff"},
		{"object#l", "log"},
	} {
		home := t.TempDir()
		put(home, "cur", b.file+":4\n")
		press, draws, ended := lens(t, home, b.dir, "object", "-s")
		state := last(draws, ended, func(d drawn) string {
			return d.State[0]
		})
		drew := func() bool { return state() != "nothing drawn\n" }
		if !settle(drew) {
			t.Fatal("the lens drew nothing")
		}
		press(outline.Key{Node: c.row})
		press(outline.Key{Name: "ENTER"})
		same(t, c.row, holds(state, c.want), c.want)
	}
}

// TestLensTyped: the typing row asks in the panel, runs it on the object.
func TestLensTyped(t *testing.T) {
	b := pickbed(t)
	did := b.pressed(t, "object#verb", "ENTER")
	want := lines("typed note", "pause")
	same(t, "object#verb", holds(did, want), want)
}

// TestLensOpen: enter hands p the word clicked, else the cursor's place,
// or the file beside the note that the word or the cursor's row names.
func TestLensOpen(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	plant(t, dir, map[string]string{"term.go": term["term.go"],
		"note": note + "1. `term.go` the view on a terminal\n"})
	row := outline.Key{Name: "ENTER",
		Node: outline.At(filepath.Join(dir, "note"), 6)}
	put(home, "cur", filepath.Join(dir, "note")+"\n")
	// a p that writes down what it is handed
	bin := t.TempDir()
	handed := stubs(t, bin, "p=p-handed")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	press, draws, ended := lens(t, home, dir, "render", "-s")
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
