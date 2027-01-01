// Package test runs ol as a host does, at the end of a pipe, in a home of the
// test's own, outside tmux and off a desk.
package test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/state"
	"sys/lib/tree"
)

// ol is the program built from this tree once for all the tests.
var ol string

// TestMain builds ol and runs the tests as from a terminal on no desk, without
// the $FR and $FR_WINDOW that sys's window tells its programs.
func TestMain(m *testing.M) {
	os.Unsetenv("FR")
	os.Unsetenv("FR_WINDOW")
	dir, err := os.MkdirTemp("", "ol")
	if err == nil {
		ol, err = build(dir)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	m.Run()
	os.RemoveAll(dir)
}

// build tangles ol and compiles it into dir's bin, as ./build does, and
// returns ol's path.
func build(dir string) (string, error) {
	tangle := filepath.Join(dir, "tangle")
	bin := filepath.Join(dir, "bin", "ol")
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

// lens is ol running, and the test the host at the other end of its pipe.
type lens struct {
	t    *testing.T
	home string        // its own, where cur is kept
	dir  string        // where it runs, and a test names paths from
	in   io.Closer     // shut as its view goes
	keys *json.Encoder // what it is sent, down in
	word string        // its word as it opened

	mu    sync.Mutex  // over the two below, which hear sets
	draws []tree.Draw // what it drew
	clip  string      // what it put on the clipboard
}

// command is ol with args, to run in dir, in this home. No tmux and no
// display are in its reach, so an ol that is wrong opens nothing on the
// person's screen. An empty $TMUX is not enough: tmux then asks the server
// on its default socket, which is theirs.
func command(dir, home string, args ...string) *exec.Cmd {
	c := exec.Command(ol, args...)
	c.Dir = dir
	// ifs is a newline alone, as an rc that starts ol exports it
	c.Env = append(os.Environ(), "HOME="+home, "TMUX=", "TMUX_PANE=",
		"TMUX_TMPDIR="+home, "DISPLAY=", "ifs="+NL)
	return c
}

// open runs ol with args in the folder dir, and waits for its first draw. at
// is cur, a thing in dir, or "." for dir itself, or "" for none. The lens has
// not the eye till FOCUS is pressed.
func open(t *testing.T, dir, at string, args ...string) *lens {
	t.Helper()
	l := &lens{t: t, home: t.TempDir(), dir: dir}
	if at != "" {
		l.set(at)()
	}
	c := command(dir, l.home, append(args, "-s")...)
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); c.Process.Kill(); c.Wait() })
	l.in, l.keys = in, json.NewEncoder(in)
	go l.hear(json.NewDecoder(out))
	if !settle(func() bool { return l.drew() != "" }) {
		t.Fatalf("ol %s drew nothing", strings.Join(args, " "))
	}
	l.word = l.last().Status
	return l
}

// ended is what a lens is taken to say as it ends.
const ended = "the lens ended"

// hear takes what the lens draws, as a view does, till it ends. A draw with no
// tree moves the cursor in the last one, and what the lens asks is its word
// till it draws again.
func (l *lens) hear(in *json.Decoder) {
	d := tree.Draw{Tree: &tree.Node{}}
	for d.Status != ended {
		var m tree.Msg
		switch err := in.Decode(&m); {
		case err != nil:
			d.Status = ended
		case m.Copy != nil:
			l.mu.Lock()
			if m.Copy.Sel == "clipboard" {
				l.clip = m.Copy.Text
			}
			l.mu.Unlock()
			continue
		case m.Ask != nil:
			d.Status = m.Ask.Prompt
		case m.Draw.Tree == nil:
			d.Cur, d.State, d.Status = m.Draw.Cur, m.Draw.State,
				m.Draw.Status
		default:
			d = *m.Draw
			d.Cur = tree.Cursor(d.Tree)
		}
		l.mu.Lock()
		l.draws = append(l.draws, d)
		l.mu.Unlock()
	}
}

// send sends the lens a key.
func (l *lens) send(k tree.Key) {
	l.keys.Encode(tree.Msg{Key: &k})
}

// press is these keys pressed, each by its name.
func (l *lens) press(keys ...string) func() {
	return func() {
		for _, k := range keys {
			l.send(tree.Key{Name: k})
		}
	}
}

// on is a move to a row, and these keys pressed there. A row is named by its
// id, as ol -p prints it in the folder: note:5 is line 5 of note.
func (l *lens) on(row string, keys ...string) func() {
	return func() {
		l.send(tree.Key{Node: l.id(row)})
		l.press(keys...)()
	}
}

// say is a verb said in a message, with no key, of a row or, with "", of the
// cursor's.
func (l *lens) say(verb, row string) func() {
	return func() {
		k := tree.Key{Verb: verb}
		if row != "" {
			k.Node = l.id(row)
		}
		l.send(k)
	}
}

// click is a right click on a word of a row: the move and enter in one key.
func (l *lens) click(row, word string) func() {
	return func() {
		l.send(tree.Key{Name: "ENTER", Node: l.id(row), Text: word})
	}
}

// head is a click on a part of the head's path, which may be no row, a left
// one saying c and a right one ENTER.
func (l *lens) head(key, part string) func() {
	return func() {
		l.send(tree.Key{Name: key,
			Node: filepath.Join(l.dir, part)})
	}
}

// sh is a script run in the folder, as from a shell beside the lens.
func (l *lens) sh(script string) func() {
	return func() { sh(l.t, l.dir, script) }
}

// set is cur set to a thing in the folder, as by another program.
func (l *lens) set(at string) func() {
	return func() {
		state.Write(l.state("cur/none"), filepath.Join(l.dir, at))
	}
}

// hold is an ed holding a file of the folder unsaved, with this text, which is
// called by the file's path, with \ for each / (held).
func (l *lens) hold(name, text string) func() {
	return func() { state.Put(l.held(name), []byte(text)) }
}

func (l *lens) held(name string) string {
	return filepath.Join(l.state("unsaved/none"), strings.ReplaceAll(
		filepath.Join(l.dir, name), "/", `\`))
}

// state is a file of the lens's state folder, by its kind, cur or unsaved, and
// its window, none outside tmux.
func (l *lens) state(name string) string {
	return filepath.Join(l.home, ".local/state/sys", name)
}

// last is the last draw, the cursor put in its tree.
func (l *lens) last() tree.Draw {
	l.mu.Lock()
	defer l.mu.Unlock()
	d := l.draws[len(l.draws)-1]
	tree.Place(d.Tree, d.Cur)
	return d
}

// each gives do every part of the last tree in turn, and how deep it is.
func (l *lens) each(do func(n *tree.Node, depth int)) {
	var walk func(ns []*tree.Node, depth int)
	walk = func(ns []*tree.Node, depth int) {
		for _, n := range ns {
			do(n, depth)
			walk(n.Kids, depth+1)
		}
	}
	walk(l.last().Tree.Kids, 0)
}

// rows is the lens as a person reads it: its word, where that is not what it
// said as it opened; then its parts, a row each, two spaces a level, and ◂ on
// the one with the cursor. A file changed is one row, its hunks left out, and
// a cursor in one is on that row.
func (l *lens) rows() string {
	s := ""
	if word := l.last().Status; word != l.word {
		s = word + NL
	}
	l.each(func(n *tree.Node, depth int) {
		switch n.Kind {
		case "hunk", "meta", "same", "add", "del":
		default:
			s += strings.Repeat("  ", depth) + n.Text + NL
		}
		if n.Cur {
			s = strings.TrimSuffix(s, NL) + " ◂" + NL
		}
	})
	return s
}

// lit is the rows lit, what s, u or X would take.
func (l *lens) lit() string {
	s := ""
	l.each(func(n *tree.Node, _ int) {
		if n.Sel {
			s += n.Text + NL
		}
	})
	return s
}

// tree is the lens as its host takes it: the kind of its tree and the thing it
// is on; then its parts, a row each, two spaces a level, each its kind, its
// text, a name in it between stars, its tags and its id, and ◂ on the one with
// the cursor; and last what the lens says.
func (l *lens) tree() string {
	root := l.last().Tree
	s := strings.TrimSpace(root.Kind+" "+root.Text) + NL
	l.each(func(n *tree.Node, depth int) {
		row, said := "", ""
		for _, r := range n.Runs {
			said += r.Text
			if r.Kind == "name" {
				row += "*" + r.Text + "*"
			} else {
				row += r.Text
			}
		}
		if said != n.Text { // the runs are another text, or none
			row = strings.TrimPrefix(row+" ≠ "+n.Text, " ≠ ")
		}
		if len(n.Tags) > 0 {
			row += " [" + strings.Join(n.Tags, " ") + "]"
		}
		s += strings.Repeat("  ", depth+1) + n.Kind + " " + row +
			"   " + n.ID
		if n.Cur {
			s += " ◂"
		}
		s += NL
	})
	return l.short(s) + l.says()
}

// says is what the lens says of itself: its name, its tally and its word.
func (l *lens) says() string {
	d := l.last()
	return l.short(strings.Join(d.State, " ") + ": " + d.Status + NL)
}

// drew is each draw so far, a row each, by the lens's name and tally.
func (l *lens) drew() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	s := ""
	for _, d := range l.draws {
		s += strings.Join(d.State, " ") + NL
	}
	return s
}

// cur says what cur is.
func (l *lens) cur() string {
	return "cur: " + l.short(state.Read(l.state("cur/none"))) + NL
}

// was is where you were, as the head says it.
func (l *lens) was() string {
	return "head: " + strings.Join(l.last().Tree.Tags, " ") + NL
}

// copied says what the clipboard was given.
func (l *lens) copied() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return "clipboard: " + l.short(l.clip) + NL
}

// ran is what the stand-ins wrote down that they were asked, a row each.
func (l *lens) ran() string {
	b, _ := os.ReadFile(os.Getenv("ASKED"))
	return l.short(string(b))
}

// kept is a row for each hunk that E left in $TMPDIR.
func kept() string {
	hunks, _ := filepath.Glob(os.TempDir() + "/hunk*.diff")
	return strings.Repeat("a hunk kept"+NL, len(hunks))
}

// id is the whole id of a row the lens shows.
func (l *lens) id(row string) string {
	id := ""
	l.each(func(n *tree.Node, _ int) {
		if l.short(n.ID) == row {
			id = n.ID
		}
	})
	if id == "" {
		l.t.Fatalf("no row %s", row)
	}
	return id
}

// short is s with the paths in it cut to start in the folder, or beside it.
func (l *lens) short(s string) string {
	return strings.NewReplacer(l.dir+"/", "",
		filepath.Dir(l.dir)+"/", "").Replace(s)
}

// step is one rule of a scenario: the rule, what is done, nil for nothing, and
// what holds after. A want that is a diff says only what changed, a row that
// goes after "- " and one that comes after "+ ", and after two blanks the row
// above one that comes in no other's place; every other row must stay as it
// was, and "" is nothing changed.
type step struct {
	rule string
	do   func()
	want string
}

// walk takes the steps in turn, and stops at one whose want, as look says it,
// does not come to hold, or does not stay.
func walk(t *testing.T, look func() string, steps []step) {
	t.Helper()
	was := look()
	for _, s := range steps {
		now, sign := look, s.want[:min(2, len(s.want))]
		if slices.Contains([]string{"", "- ", "+ ", "  "}, sign) {
			now = func() string { return changes(was, look()) }
		}
		if s.do != nil {
			s.do()
			settle(func() bool { return now() == s.want })
			time.Sleep(200 * time.Millisecond)
		}
		if got := now(); got != s.want {
			t.Fatalf("%s: got\n%s\nwant\n%s", s.rule, got, s.want)
		}
		was = look()
	}
}

// changes is what changed from was to now, as a step's want says it.
func changes(was, now string) string {
	a, b := strings.SplitAfter(was, NL), strings.SplitAfter(now, NL)
	s, above := "", "" // above is the row above, where it is not shown yet
	for len(a) > 0 || len(b) > 0 {
		switch {
		case len(a) > 0 && len(b) > 0 && a[0] == b[0]:
			above, a, b = "  "+a[0], a[1:], b[1:]
		case len(a) > 0 && !slices.Contains(b, a[0]):
			s, above, a = s+"- "+a[0], "", a[1:]
		default:
			s, above, b = s+above+"+ "+b[0], "", b[1:]
		}
	}
	return s
}

// all is these looks as one, each under the last.
func all(looks ...func() string) func() string {
	return func() string {
		s := ""
		for _, look := range looks {
			s += look()
		}
		return s
	}
}

// settle waits until ok holds, up to five seconds, for check runs every
// package's tests at once.
func settle(ok func() bool) bool {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		if ok() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ok()
}

// same fails t, saying what it was and got and want, where they differ.
func same(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got\n%s\nwant\n%s", what, got, want)
	}
}

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string {
	return strings.Join(rows, NL) + NL
}

// stubs puts stand-ins first on the path, then this tree's scripts, so that
// none runs as installed, and skips t where there is no 9 to run a script. A
// name is a program in stubs/, or, with none there, a copy of record; each
// writes down what it is asked (ran). The one named editor is git's.
func stubs(t *testing.T, names ...string) {
	t.Helper()
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9")
	}
	bin := t.TempDir()
	for _, name := range names {
		b, err := os.ReadFile(filepath.Join("stubs", name))
		if os.IsNotExist(err) {
			b, err = os.ReadFile("stubs/record")
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(bin, name), b, 0o755)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	scripts, _ := filepath.Abs("../../../sh")
	t.Setenv("PATH", bin+":"+scripts+":"+os.Getenv("PATH"))
	t.Setenv("ASKED", filepath.Join(t.TempDir(), "asked"))
	t.Setenv("GIT_EDITOR", "editor")
}

// config sets one thing in the person's git config.
func config(t *testing.T, key, value string) {
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", key)
	t.Setenv("GIT_CONFIG_VALUE_0", value)
}

// sh runs a script in dir, and fails t where one of its commands fails.
func sh(t *testing.T, dir, script string) {
	t.Helper()
	c := exec.Command("sh", "-ec", script)
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", script, err, out)
	}
}
