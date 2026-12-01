package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// logged is the log under home as a line, a place, under the verb that
// ran on it, each (`sh/c:/one line per place/`).
func logged(home string) string {
	b, _ := os.ReadFile(filepath.Join(home, ".config", "sys", "log"))
	return "log: " + strings.ReplaceAll(strings.TrimSpace(string(b)), "\n",
		" | ") + "\n"
}

// TestLog: the log keeps a place once, under the last verb that ran on it.
func TestLog(t *testing.T) {
	if _, err := exec.LookPath("9"); err != nil {
		t.Skip("no 9")
	}
	home, bin, work := t.TempDir(), t.TempDir(), t.TempDir()
	scripts(t, bin, "c", "m", "places")
	plant(t, work, map[string]string{"note": note,
		"build": "#!/bin/sh\n", "gone": ""})
	// in no tmux, so that cur is the window none's
	env := append(slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "TMUX")
	}), "HOME="+home, "PATH="+bin+":"+os.Getenv("PATH"))
	for _, s := range []struct {
		run  []string
		want string // what it says, then the log
	}{
		{[]string{"c", "-v", "o", "build"}, `build
log: o build
`},
		{[]string{"c", "note"}, `note
log: o build | c note
`},
		{[]string{"c", "build"}, `build
log: c note | o build
`},
		{[]string{"m"}, `o build
c note
log: c note | o build
`},
		{[]string{"m", "1"}, `note
log: c note | o build
`},
		{[]string{"c", "-v", "e", "build"}, `build
log: c note | e build
`},
		{[]string{"c", "-v", "e", "note:3"}, `note
log: c note | e build | e note:3
`},
		{[]string{"c", "note:5"}, `note
log: c note | e build | e note:3 | c note:5
`},
		{[]string{"c", "-v", "e", "gone"}, `gone
log: c note | e build | e note:3 | c note:5 | e gone
`},
		{[]string{"rm", "gone"},
			`log: c note | e build | e note:3 | c note:5 | e gone
`},
		{[]string{"places"}, `log: e build | e note:5
`},
	} {
		name := s.run[0]
		if _, err := os.Stat(filepath.Join(bin, name)); err == nil {
			name = filepath.Join(bin, name)
		}
		c := exec.Command(name, s.run[1:]...)
		c.Env, c.Dir = env, work
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v: %s", s.run, err, out)
		}
		got := strings.ReplaceAll(string(out)+logged(home), work+"/",
			"")
		if got != s.want {
			t.Errorf("%s: got\n%swant\n%s", s.run, got, s.want)
		}
	}
}
