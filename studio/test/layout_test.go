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

// TestLayout: the first shell is the panel, the rest a golden spiral above.
func TestLayout(t *testing.T) {
	studio, dir := built(t), t.TempDir()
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
outline  studio show outline
build
`, `62
  38
    62 outline  studio show outline
    38 build
  62 source  ed -f
38 shell [panel]
`},
		{`studio
view
  source  ed -f
  outline  studio show outline
fm  fm -f
`, `100
  38 fm  fm -f [face]
  62 view  ed -f
    source  ed -f
    outline  studio show outline
`},
		{`studio
fm  62%  fm -f
shell
`, "frame:2: fm: a slot takes its room by its place in the order," +
			" not by a share\n"},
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
