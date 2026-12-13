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

// placed is a slot as fr slots says it.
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
		{`fr
fm  fm
`, `100 fm  fm [face]
`},
		{`fr
fm  fm
shell
`, `62 fm  fm [face]
38 shell [panel]
`},
		{`fr
view  ed
fm  fm
shell
`, `62
  38 fm  fm [face]
  62 view  ed
38 shell [panel]
`},
		{`fr
edit  ed
shell
render  ol render
build
`, `62
  38
    62 render  ol render
    38 build
  62 edit  ed
38 shell [panel]
`},
		{`fr
view
  edit  ed
  render  ol render
fm  fm
`, `100
  38 fm  fm [face]
  62 view  ed
    edit  ed
    render  ol render
`},
		{`fr
view  ed
fm  24%  fm
shell
`, `62
  24 fm  fm [face]
  76 view  ed
38 shell [panel]
`},
		{`fr
view  70%  ed
fm  fm
`, `100
  30 fm  fm [face]
  70 view  ed
`},
		{`fr
fm  24%  fm
shell
`, `24 fm  fm [face]
76 shell [panel]
`},
		{`fr
fm  240%  fm
shell
`, text("frame:2: fm: a share is a part of its room, 1% to 99%")},
		{`fr
view  70%  ed
fm  24%  fm
`, text("frame:3: fm: view writes a share already, and one slot may")},
		{`fr
view
  edit  24%  ed
`, text("frame:3: edit: a tab takes its slot's room, and writes no share")},
	} {
		os.WriteFile(filepath.Join(dir, "frame"), []byte(c.frame),
			0o644)
		cmd := exec.Command(fr, "slots", "frame")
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
