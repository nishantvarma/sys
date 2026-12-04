package test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// placed is a slot as studio slots says it.
type placed struct {
	Name   string
	Weight int
	Run    string
	Kids   []placed
	Tabs   []placed
	Panel  bool
	Face   bool
}

// spun is slots as text, a slot a line, two spaces a level: its weight,
// its name and what runs in it, as a frame says them, and its part in the
// frame; under it the slots it is split into, or its tabs.
func spun(ps []placed, depth int) string {
	s := ""
	for _, p := range ps {
		line := strconv.Itoa(p.Weight) + " " + p.Name
		if p.Run != "" {
			line += "  " + p.Run
		}
		if p.Panel {
			line += " [panel]"
		}
		if p.Face {
			line += " [face]"
		}
		pad := strings.Repeat("  ", depth)
		s += pad + strings.TrimSpace(line) + "\n"
		s += spun(p.Kids, depth+1)
		for _, tb := range p.Tabs {
			s += pad + "  " + tb.Name + "  " + tb.Run + "\n"
		}
	}
	return s
}

// TestLayout: the first shell is the panel, the rest a golden spiral
// above, but for a slot that writes its share, which keeps it.
func TestLayout(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct{ frame, want string }{
		{`studio
fm  fm -f
`, `100 fm  fm -f [face]
`},
		{`studio
fm  fm -f
shell
`, `62 fm  fm -f [face]
38 shell [panel]
`},
		{`studio
view  ed -f
fm  fm -f
shell
`, `62
  38 fm  fm -f [face]
  62 view  ed -f
38 shell [panel]
`},
		{`studio
source  ed -f
shell
render  studio show render
build
`, `62
  38
    62 render  studio show render
    38 build
  62 source  ed -f
38 shell [panel]
`},
		{`studio
view
  source  ed -f
  render  studio show render
fm  fm -f
`, `100
  38 fm  fm -f [face]
  62 view  ed -f
    source  ed -f
    render  studio show render
`},
		{`studio
view  ed -f
fm  24%  fm -f
shell
`, `62
  24 fm  fm -f [face]
  76 view  ed -f
38 shell [panel]
`},
		{`studio
view  70%  ed -f
fm  fm -f
`, `100
  30 fm  fm -f [face]
  70 view  ed -f
`},
		{`studio
fm  24%  fm -f
shell
`, `24 fm  fm -f [face]
76 shell [panel]
`},
		{`studio
fm  240%  fm -f
shell
`, "frame:2: fm: a share is a part of its room, 1% to 99%\n"},
		{`studio
view  70%  ed -f
fm  24%  fm -f
`, "frame:3: fm: view writes a share already, and one slot may\n"},
		{`studio
view
  source  24%  ed -f
`, "frame:3: source: a tab takes its slot's room, and writes no" +
			" share\n"},
	} {
		os.WriteFile(filepath.Join(dir, "frame"), []byte(c.frame),
			0o644)
		cmd := exec.Command(studio, "slots", "frame")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		got := strings.ReplaceAll(string(out), dir+"/", "")
		var ps []placed
		if err == nil && json.Unmarshal(out, &ps) == nil {
			got = spun(ps, 0)
		}
		if got != c.want {
			t.Errorf("%sgot\n%swant\n%s", c.frame, got, c.want)
		}
	}
}

// TestReply: told gio's window, studio's verbs ask the window and wait on
// its answer; with no window to give one, each says so. Told nothing, in
// no pane, tab and panel are in no frame, and say that.
func TestReply(t *testing.T) {
	home := t.TempDir()
	const none = "the window gave no answer\n"
	for _, c := range []struct {
		told string
		args []string
		want string
	}{
		{"none", []string{"send", "shell", "make"}, none},
		{"none", []string{"read", "shell"}, none},
		{"none", []string{"tab"}, none},
		{"none", []string{"tab", "next"}, none},
		{"none", []string{"panel"}, none},
		{"none", []string{"hand", "ls"}, none},
		{"", []string{"tab", "next"}, "not in a frame\n"},
		{"", []string{"panel"}, "not in a frame\n"},
	} {
		cmd := exec.Command(studio, c.args...)
		cmd.Env = append(os.Environ(), "HOME="+home, "TMUX=",
			"TMUX_PANE=", "STUDIO_WINDOW="+c.told)
		out, err := cmd.CombinedOutput()
		if err == nil || string(out) != c.want {
			t.Errorf("%v, told %q: %q, %v; want %q and a failure",
				c.args, c.told, out, err, c.want)
		}
	}
}
