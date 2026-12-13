// Package test runs fr as its hosts do: the frame on a tmux server of
// the test's own.
package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	. "sys/lib/char"
)

// fr is the program built from this tree once for all the tests, in a
// tree of their own with sys's frame beside its bin, where fr finds it
// (`cmd/fr/4-main/01-root.go`).
var fr string

// TestMain builds fr and runs the tests as from a terminal in no
// frame, wherever they are run: the $FR and $FR_WINDOW that sys's
// window tells its programs would send fr's verbs to the window, not
// to the test's tmux server. A shell keeps no history, which it would
// write as its server ends, while the test removes its home.
func TestMain(m *testing.M) {
	os.Unsetenv("FR")
	os.Unsetenv("FR_WINDOW")
	os.Setenv("HISTFILE", "")
	dir, err := os.MkdirTemp("", "fr")
	if err == nil {
		fr, err = build(dir)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	m.Run()
	os.RemoveAll(dir)
}

// build tangles fr and compiles it into dir's bin, as ./build does,
// links sys's frame beside it, and returns fr's path.
func build(dir string) (string, error) {
	tangle := filepath.Join(dir, "tangle")
	bin := filepath.Join(dir, "bin", "fr")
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
	frame, err := filepath.Abs(filepath.Join("..", "frame"))
	if err == nil {
		err = os.MkdirAll(filepath.Join(dir, "cmd", "fr"), 0o755)
	}
	if err == nil {
		err = os.Symlink(frame,
			filepath.Join(dir, "cmd", "fr", "frame"))
	}
	return bin, err
}

// needs skips a test of a program this machine lacks.
func needs(t *testing.T, programs ...string) {
	t.Helper()
	for _, p := range programs {
		if _, err := exec.LookPath(p); err != nil {
			t.Skip("no " + p)
		}
	}
}

// scripts copies the sys scripts named from sh/ into bin, as ./build does.
func scripts(t *testing.T, bin string, names ...string) {
	t.Helper()
	for _, f := range names {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "sh", f))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(bin, f), b, 0o755)
	}
}

// stubs plants the programs of stubs/ in dir, as copied does, and says in
// $ASKED, the file returned, where those that write down what they are
// asked write it.
func stubs(t *testing.T, dir string, names ...string) string {
	t.Helper()
	asked := filepath.Join(t.TempDir(), "asked")
	t.Setenv("ASKED", asked)
	copied(t, dir, names...)
	return asked
}

// copied plants the programs of stubs/ in dir, each "name", or "name=file"
// for a file of another name, a name with no file being a copy of told.
func copied(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		file := name
		if n, f, ok := strings.Cut(name, "="); ok {
			name, file = n, f
		}
		b, err := os.ReadFile(filepath.Join("stubs", file))
		if os.IsNotExist(err) {
			b, err = os.ReadFile("stubs/told")
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name), b, 0o755)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

// plant writes files under dir, making their folders; a file that starts
// #! is made to run.
func plant(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		p := filepath.Join(dir, name)
		mode := os.FileMode(0o644)
		if strings.HasPrefix(text, "#!") {
			mode = 0o755
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
}

// settle waits until ok holds, up to five seconds, for check runs every
// package's tests at once, and a shell starts slowly beside them.
func settle(ok func() bool) bool {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		if ok() {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return ok()
}

// holds waits up to a few seconds for what to say want, and returns what
// it says a while after, so that a want that does not stay fails. A hook
// or a click's script may act late.
func holds(what func() string, want string) string {
	settle(func() bool { return what() == want })
	time.Sleep(300 * time.Millisecond)
	return what()
}

// step is a thing done, and what comes to hold after it.
type step struct {
	do   func()
	want string
}

// walk does each step in turn, and stops at one whose want does not hold.
func walk(t *testing.T, now func() string, steps []step) {
	t.Helper()
	for i, s := range steps {
		s.do()
		if got := holds(now, s.want); got != s.want {
			t.Fatalf("step %d: got\n%s\nwant\n%s", i, got, s.want)
		}
	}
}

// same fails t, saying what it was and got and want, where they differ.
func same(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("%s: got\n%s\nwant\n%s", what, got, want)
	}
}

// lines is a text of these rows, one a line, without a last newline.
func lines(rows ...string) string { return strings.Join(rows, NL) }

// text is these rows as a file holds them, each ended by a newline.
func text(rows ...string) string { return strings.Join(rows, NL) + NL }
