package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// view is the note in go (`cmd/studio/test/studio_test.go:/const note/`):
// a view and its messages, which draw sends and show asks for.
const view = `package view

// view is a program and its view.
type view struct{ messages []string }

// draw sends the view its messages.
func draw(v view) []string { return v.messages }

func show() []string { return draw(view{}) }
`

// TestDef: def hands gopls the word's first match on the address's line,
// cur's by default, and says where it is defined to c; what it cannot find
// it says in a line, and cur stays.
func TestDef(t *testing.T) {
	// gopls is where go install puts it, if not on PATH.
	gopls, err := exec.LookPath("gopls")
	if err != nil {
		dir, _ := exec.Command("go", "env", "GOPATH").Output()
		gopls = filepath.Join(strings.TrimSpace(string(dir)), "bin",
			"gopls")
	}
	if _, err := os.Stat(gopls); err != nil {
		t.Skip("no gopls")
	}
	m := newMemory(t)
	scripts(t, m.bin, "def")
	plant(t, m.work, map[string]string{"go.mod": "module view\n",
		"view.go": view})

	// gopls is bin's alone, so a row can take it away.
	var path []string
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if _, err := os.Stat(filepath.Join(d, "gopls")); err != nil {
			path = append(path, d)
		}
	}
	link := filepath.Join(m.bin, "gopls")
	if err := os.Symlink(gopls, link); err != nil {
		t.Fatal(err)
	}
	env := append(slices.DeleteFunc(os.Environ(), func(v string) bool {
		return strings.HasPrefix(v, "TMUX") ||
			strings.HasPrefix(v, "STUDIO") ||
			strings.HasPrefix(v, "PATH=")
	}), "HOME="+m.home,
		"PATH="+m.bin+":"+strings.Join(path, ":"))

	for _, s := range []struct {
		run  []string
		want string // what it says, then cur
	}{
		{[]string{"c", "view.go:7"}, "view.go\ncur: view.go:7"},
		{[]string{"def", "view"}, "view.go\ncur: view.go:4"},
		{[]string{"def", "draw", "view.go:9"},
			"view.go\ncur: view.go:7"},
		{[]string{"def"}, "def: which word?\ncur: view.go:7"},
		{[]string{"def", "show"},
			"def: show is not on view.go:7\ncur: view.go:7"},
		{[]string{"def", "view", "note"},
			"def: note is not go\ncur: view.go:7"},
		{[]string{"def", "view", "view.go:3"},
			"def: no definition of view\ncur: view.go:7"},
		{[]string{"rm", link}, "cur: view.go:7"},
		{[]string{"def", "view"}, "def: no gopls\ncur: view.go:7"},
	} {
		name := s.run[0]
		if _, err := os.Stat(filepath.Join(m.bin, name)); err == nil {
			name = filepath.Join(m.bin, name)
		}
		c := exec.Command(name, s.run[1:]...)
		c.Dir, c.Env = m.work, env
		out, _ := c.CombinedOutput()
		cur, _ := os.ReadFile(filepath.Join(m.home,
			".local/state/sys/cur/none"))
		got := strings.ReplaceAll(string(out)+"cur: "+
			strings.TrimSpace(string(cur)), m.work+"/", "")
		same(t, strings.Join(s.run, " "), got, s.want)
	}
}
