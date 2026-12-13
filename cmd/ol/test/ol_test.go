// Package test runs ol as a host does, at the end of a pipe, in a home of
// the test's own, outside tmux and outside a frame.
package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ol is the program built from this tree once for all the tests.
var ol string

// TestMain builds ol and runs the tests as from a terminal in no frame,
// without the $STUDIO and $STUDIO_WINDOW that gio's window tells its
// programs.
func TestMain(m *testing.M) {
	os.Unsetenv("STUDIO")
	os.Unsetenv("STUDIO_WINDOW")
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

// stubs plants the programs of stubs/ in dir, each "name", or "name=file"
// for a file of another name, a name with no file being a copy of record;
// they write to the file returned, which is their $ASKED.
func stubs(t *testing.T, dir string, names ...string) string {
	t.Helper()
	asked := filepath.Join(t.TempDir(), "asked")
	t.Setenv("ASKED", asked)
	for _, name := range names {
		file := name
		if n, f, ok := strings.Cut(name, "="); ok {
			name, file = n, f
		}
		b, err := os.ReadFile(filepath.Join("stubs", file))
		if os.IsNotExist(err) {
			b, err = os.ReadFile("stubs/record")
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name), b, 0o755)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return asked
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

// lines is a text of these rows, one a line, without a last newline.
func lines(rows ...string) string { return strings.Join(rows, "\n") }

// holds waits up to a few seconds for what to say want, and returns what
// it says a while after, so that a want that does not stay fails.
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

// walk does each step in turn, and stops at one whose want does not come
// to hold, as now says it, or does not stay (holds).
func walk(t *testing.T, now func() string, steps []step) {
	t.Helper()
	for i, s := range steps {
		s.do()
		if got := holds(now, s.want); got != s.want {
			t.Fatalf("step %d: got\n%s\nwant\n%s", i, got, s.want)
		}
	}
}
