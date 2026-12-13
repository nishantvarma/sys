package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// logged is the log under home on one line, each entry a verb and an
// address, its time left out (`sh/m:/-v records/`).
func logged(home string) string {
	b, _ := os.ReadFile(filepath.Join(home, ".local/state/sys/log"))
	var l []string
	for _, s := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		_, s, _ = strings.Cut(s, " ")
		l = append(l, s)
	}
	return "log: " + strings.Join(l, " | ") + "\n"
}

// memory runs c, m and places from bin in work, a folder of the
// canonical note, with no tmux, so that cur is the window none's.
type memory struct{ home, bin, work string }

func newMemory(t *testing.T) memory {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9")
	}
	m := memory{t.TempDir(), t.TempDir(), t.TempDir()}
	scripts(t, m.bin, "c", "m", "places")
	plant(t, m.work, map[string]string{"note": note,
		"build": "#!/bin/sh\n", "gone": ""})
	return m
}

// command is a command, a script of bin's by its name, to run in work.
func (m memory) command(run ...string) *exec.Cmd {
	name := run[0]
	if _, err := os.Stat(filepath.Join(m.bin, name)); err == nil {
		name = filepath.Join(m.bin, name)
	}
	c := exec.Command(name, run[1:]...)
	c.Dir = m.work
	c.Env = append(slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "TMUX") ||
			strings.HasPrefix(v, "STUDIO")
	}), "HOME="+m.home, "PATH="+m.bin+":"+os.Getenv("PATH"))
	return c
}

// run runs a command and gives what it says, the folder cut from its
// paths; a command that fails fails t.
func (m memory) run(t *testing.T, run ...string) string {
	t.Helper()
	out, err := m.command(run...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v: %s", run, err, out)
	}
	return strings.ReplaceAll(string(out), m.work+"/", "")
}

// TestLog: c sets cur and keeps the place before, m -v records cur, and
// places keeps a place's newest line a day, of what is not gone.
func TestLog(t *testing.T) {
	m := newMemory(t)
	for _, s := range []struct {
		run  []string
		want string // what it says, then the log
	}{
		{[]string{"c", "build"}, "build\nlog: \n"},
		{[]string{"c", "note:3"}, "note\nlog: \n"},
		{[]string{"c", "-"}, "build\nlog: \n"},
		{[]string{"m", "-v", "e"}, "log: e note:3\n"},
		{[]string{"c", "build"}, "build\nlog: e note:3\n"},
		{[]string{"c", "-"}, "note:3\nlog: e note:3\n"},
		{[]string{"m", "-v", "c"}, "log: e note:3 | c build\n"},
		{[]string{"m"},
			"build\nnote:3\nlog: e note:3 | c build\n"},
		{[]string{"m", "1"}, "note:3\nlog: e note:3 | c build\n"},
		{[]string{"c", "note:5"}, "note\nlog: e note:3 | c build\n"},
		{[]string{"m", "-v", "e"},
			"log: e note:3 | c build | e note:5\n"},
		{[]string{"c", "gone"},
			"gone\nlog: e note:3 | c build | e note:5\n"},
		{[]string{"m", "-v", "e"},
			"log: e note:3 | c build | e note:5 | e gone\n"},
		{[]string{"rm", "gone"},
			"log: e note:3 | c build | e note:5 | e gone\n"},
		{[]string{"places"}, "log: c build | e note:5\n"},
	} {
		got := m.run(t, s.run...) + strings.ReplaceAll(logged(m.home),
			m.work+"/", "")
		if got != s.want {
			t.Errorf("%s: got\n%swant\n%s", s.run, got, s.want)
		}
	}
}

// TestMemory: m ranks a place, a file, by the days it was touched, each
// worth 2^(-days/7), and offers its newest address, above a sixteenth.
func TestMemory(t *testing.T) {
	m := newMemory(t)
	type touch struct {
		days int    // ago
		line string // the verb and the address
	}
	for _, c := range []struct {
		log  []touch
		want string // m after here
	}{
		// newer first
		{[]touch{{7, "e build"}, {0, "e note"}}, "note\nbuild\n"},
		// a day once: a burst today ties one touch, the newer first
		{[]touch{{0, "e build"}, {0, "e build"}, {0, "e build"},
			{0, "e note"}}, "note\nbuild\n"},
		// a habit outranks a burst
		{[]touch{{3, "e note"}, {2, "e note"}, {1, "e note"},
			{0, "e build"}, {0, "e build"}, {0, "e build"}},
			"note\nbuild\n"},
		// a place is its file, under its newest line
		{[]touch{{2, "e note:3"}, {1, "c note:5"}, {0, "e build"}},
			"note:5\nbuild\n"},
		// below a sixteenth not offered: once four weeks ago is a
		// sixteenth
		{[]touch{{30, "e build"}, {28, "e note"}}, "note\n"},
	} {
		now := time.Now().Unix()
		var log strings.Builder
		for i, l := range c.log {
			at := now - int64(l.days)*86400 - int64(len(c.log)-i)
			verb, addr, _ := strings.Cut(l.line, " ")
			fmt.Fprintf(&log, "%d %s %s/%s\n", at, verb, m.work,
				addr)
		}
		p := filepath.Join(m.home, ".local/state/sys/log")
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(log.String()), 0o644)
		_, got, _ := strings.Cut(m.run(t, "m"), "\n")
		if got != c.want {
			t.Errorf("%v: got\n%swant\n%s", c.log, got, c.want)
		}
	}
}
