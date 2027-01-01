// Package test drives fm as a host does, through its stream (fm -s):
// keys go in as JSON lines and what it shows comes back, so a check reads
// what a person would see, and the folder it changed.
package test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	. "sys/lib/char"
	"sys/lib/tree"
	"sys/lib/vt"
)

// canon is the folder each test stands in, or part of it, a course's:
// numbered rows first and in their order, a folder among the files, then
// folders, then files
// (`doc/usage.md:/A name that starts with a number/`). tail is its rows
// past the numbered ones, as fm lists them.
var canon = []string{"01-lecture", "02-lab/", "03-exam", "notes/",
	"readings", "syllabus"}

const tail = " notes readings syllabus"

// built is fm made from this tree as ./build makes it, tangled and then
// compiled once for all the tests, in a folder removed after them.
var built string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "fm")
	if err == nil {
		built, err = build(dir, "fm")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	m.Run()
	os.RemoveAll(dir)
}

// build tangles a program of this tree and compiles it into dir, as
// ./build does, and returns its path.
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

// made is a folder holding names as ls -F writes them: a folder's ends in
// /, a link's, to nowhere, in @, and a file's, empty, in neither; a name
// under a folder makes the folder too.
func made(t *testing.T, names ...string) string {
	dir := t.TempDir()
	for _, n := range names {
		p := filepath.Join(dir, strings.TrimRight(n, "/@"))
		os.MkdirAll(filepath.Dir(p), 0o755)
		switch {
		case strings.HasSuffix(n, "/"):
			os.Mkdir(p, 0o755)
		case strings.HasSuffix(n, "@"):
			os.Symlink("nowhere", p)
		default:
			os.WriteFile(p, nil, 0o644)
		}
	}
	return dir
}

// holds is what dir holds, by name, as made takes it: ls -AF.
func holds(dir string) string {
	ents, _ := os.ReadDir(dir)
	var names []string
	for _, e := range ents {
		switch {
		case e.Type()&os.ModeSymlink != 0:
			names = append(names, e.Name()+"@")
		case e.IsDir():
			names = append(names, e.Name()+"/")
		default:
			names = append(names, e.Name())
		}
	}
	return strings.Join(names, " ")
}

// put writes a file, making the folders it is in.
func put(p, text string) {
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(text), 0o644)
}

// read is the text of the file at p, empty when there is none.
func read(p string) string {
	b, _ := os.ReadFile(p)
	return string(b)
}

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }

// hold is eds holding files of a folder unsaved in this window: a text for
// each, called by its path, with \ for each /.
func hold(home, dir string, names ...string) {
	for _, n := range names {
		p := strings.ReplaceAll(filepath.Join(dir, n), "/", `\`)
		put(filepath.Join(kept(home, "unsaved"), p), text(n))
	}
}

// kept is where this window, none outside tmux, keeps its state of a kind in
// a home.
func kept(home, kind string) string {
	return filepath.Join(home, ".local/state/sys", kind, "none")
}

// until is whether ok comes to hold within five seconds.
func until(ok func() bool) bool {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		if ok() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ok()
}

// stand is a PATH whose first folder holds stand-ins, each a name and the
// sh it runs, and a zoxide that does nothing where none is given, for every
// cd tells zoxide, and the real one would write in a home the test removes.
func stand(t *testing.T, sh map[string]string) string {
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "zoxide"), []byte(text("#!/bin/sh")),
		0o755)
	for name, body := range sh {
		os.WriteFile(filepath.Join(bin, name),
			[]byte(text("#!/bin/sh", body)), 0o755)
	}
	return "PATH=" + bin + ":" + os.Getenv("PATH")
}

// words is stand's PATH with this tree's own words behind the stand-ins.
func words(t *testing.T, sh map[string]string) string {
	own, _ := filepath.Abs("../../../sh")
	return stand(t, sh) + ":" + own
}

// reads keeps what is written on a terminal, from its pty's other end:
// all is what it has kept so far.
func reads(pty *os.File) (all func() string) {
	var mu sync.Mutex
	var kept strings.Builder
	go func() {
		for b := make([]byte, 4096); ; {
			n, err := pty.Read(b)
			mu.Lock()
			kept.Write(b[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		return kept.String()
	}
}

// command is fm run with args as every test runs it: in a home of its own,
// with no tmux, display or desk in its reach, with zoxide stood in for
// (stand), and take a plain rm, unless env, put last in its environment, says
// otherwise.
func command(t *testing.T, env []string, args ...string) *exec.Cmd {
	c, home := exec.Command(built, args...), t.TempDir()
	c.Env = append(os.Environ(), "HOME="+home, "TMUX=", "TMUX_PANE=",
		"TMUX_TMPDIR="+home, "DISPLAY=", "FR=", "FR_WINDOW=",
		stand(t, map[string]string{"take": `rm -r "$@"`}))
	c.Env = append(c.Env, env...)
	return c
}

// ended is fm's foot once it has ended, and shows nothing more.
const ended = "(ended)"

// fm is fm -s on dir, and a way to press a key in it (started).
func fm(t *testing.T, dir string, env ...string) func(key,
	row string) (string, string) {
	press, _ := started(t, []string{"-s", dir}, dir, false, env...)
	return press
}

// started is fm run with args, off a desk unless env says one, and a way to
// press a key on a row, named from dir, or on the cursor's: it answers with
// what fm shows next, where you were (tree.Was) if it says so, then its
// rows in order, the cursor's marked > and one cut :cut, and its foot, the
// bottom line, its word and then its state, or what it asks, with the line it
// offers. A key that starts with = answers with the rest, typed, one with !
// gives that line up, one that starts with : is a verb and its text, and WAKE
// is none pressed: fm draws by itself. With cons fm's error and controlling
// terminal are a pty, its console, as sys's window gives one (vt.Start), and
// its other end comes back too.
func started(t *testing.T, args []string, dir string, cons bool,
	env ...string) (func(key, row string) (string, string), *os.File) {
	c := command(t, env, args...)
	in, _ := c.StdinPipe()
	out, _ := c.StdoutPipe()
	var pty *os.File
	if cons {
		f, err := vt.Start(c, 80, 24)
		if err != nil {
			t.Fatal(err)
		}
		pty = f
	} else if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if pty != nil {
			pty.Close() // hangs up first: a child may wait there
		}
		in.Close()
		c.Wait()
	})
	dec := json.NewDecoder(bufio.NewReader(out))
	enc := json.NewEncoder(in)
	rows := ""
	shown := func() (string, string) {
		var m tree.Msg
		err := dec.Decode(&m)
		if m.Copy != nil { // for the clipboard, and a draw follows
			m = tree.Msg{}
			err = dec.Decode(&m)
		}
		switch {
		case err == io.EOF:
			return "", ended
		case err != nil:
			t.Fatal(err)
		case m.Ask != nil:
			return rows, m.Ask.Prompt + m.Ask.Def
		}
		rs := m.Draw.Tree.Tags // what its head has beside the folder
		for _, k := range m.Draw.Tree.Kids {
			row := k.Text
			if k.Cur {
				row = ">" + row
			}
			if strings.Join(k.Tags, " ") == "cut" {
				row += ":cut"
			}
			rs = append(rs, row)
		}
		rows = strings.Join(rs, " ")
		return rows, strings.TrimSpace(m.Draw.Status + "  " +
			strings.Join(m.Draw.State, " "))
	}
	shown()
	return func(key, row string) (string, string) {
		if key == "WAKE" {
			return shown()
		}
		if key != "" && strings.Contains("=!", key[:1]) {
			enc.Encode(tree.Msg{Answer: &tree.Answer{
				Text: key[1:], OK: key[0] == '='}})
			return shown()
		}
		k := tree.Key{Name: key}
		if said, ok := strings.CutPrefix(key, ":"); ok {
			k.Name = ""
			k.Verb, k.Text, _ = strings.Cut(said, " ")
		}
		if k.Node = row; row != "" && !filepath.IsAbs(row) {
			k.Node = filepath.Join(dir, row)
		}
		enc.Encode(tree.Msg{Key: &k})
		return shown()
	}, pty
}

// terminal is fm on dir run on a terminal of its own, as from a shell: its
// pty, and what fm has written there so far (reads).
func terminal(t *testing.T, dir string) (*os.File, func() string) {
	c := command(t, nil, dir)
	pty, err := vt.Start(c, 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Process.Kill(); pty.Close(); c.Wait() })
	return pty, reads(pty)
}

// step is a key pressed on a row, named from the folder, or on the
// cursor's, and what fm shows after: its rows, the cursor's marked >, and
// its foot.
type step struct{ key, row, rows, foot string }

// walk presses each step's key in turn, and says where what fm shows is
// not the step's.
func walk(t *testing.T, press func(key, row string) (string, string),
	steps []step) {
	t.Helper()
	for _, s := range steps {
		rows, foot := press(s.key, s.row)
		if rows != s.rows || foot != s.foot {
			t.Errorf("%s %s: %q %q, want %q %q", s.key, s.row,
				rows, foot, s.rows, s.foot)
		}
	}
}
