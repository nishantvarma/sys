package main

import (
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/key"

	"sys/state"
)

// committed makes dir a git repository, all it holds committed
func committed(t *testing.T, dir string) {
	for _, args := range [][]string{{"init", "-q"}, {"add", "."},
		{"commit", "-qm", "the folder"}} {
		c := exec.Command("git", "-C", dir, "-c", "user.name=t",
			"-c", "user.email=t@t")
		c.Args = append(c.Args, args...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

// The lens shows as on the terminal, Tab turning it as a frame's tabs:
// render, diff, then back.
func TestLens(t *testing.T) {
	stand(t, nil)
	dir := folder(t)
	committed(t, dir)
	state.Write(state.Path("cur", "none"),
		filepath.Join(dir, "messages")+":1")
	v := alone(t, "studio", "show", "-s")
	r, until, _ := drive(v, image.Pt(760, 560))
	p := v.s.order[0]
	// said is the lens, as its state says it, and the kind of tree it
	// drew, once the window draws line
	said := func(line string) func() string {
		return func() string {
			if p.tree == nil || len(p.state) == 0 {
				return ""
			}
			if !holds(p, line) {
				return "no " + line + " in\n" +
					strings.Join(shows(p), "\n")
			}
			return strings.TrimSpace(p.state[0] + " " +
				p.tree.Kind)
		}
	}
	tab := send(r, press(key.NameTab, 0))
	picture := said(" view      │ term │")
	unchanged := said("  no change since the last commit, or not tracked")
	walk(t, until, []step{
		{"the lens drawn", nil, picture, "render picture"},
		{"tab", tab, unchanged, "diff"},
		{"tab", tab, picture, "render picture"},
	})
}

// The wheel moves the diff's cursor a row a notch, rows naming no line too.
func TestLensWheel(t *testing.T) {
	stand(t, nil)
	dir := folder(t)
	committed(t, dir)
	a := filepath.Join(dir, "arch.txt")
	os.WriteFile(a, []byte("Z"+arch), 0o644)
	state.Write(state.Path("cur", "none"), a) // bare, as fm says it
	v := alone(t, "studio", "show", "diff", "-s")
	r, until, _ := drive(v, image.Pt(760, 560))
	p := v.s.order[0]
	pos := func() string { // where the view says its cursor is, k/n, last
		f := strings.Fields(strings.Join(shows(p), "\n"))
		if len(f) == 0 {
			return ""
		}
		return f[len(f)-1]
	}
	// the diff's ten rows: four of its header, the hunk's head, work
	// removed and added, and three kept
	for i := 1; i <= 10; i++ {
		if i > 1 { // each at a time of its own, a notch apart
			when := time.Duration(i) * time.Second
			r.Queue(notch(f32.Pt(100, 100), when))
		}
		want := fmt.Sprintf("%d/10", i)
		if !until(func() bool { return pos() == want }) {
			t.Fatalf("notch %d: %s, want %s", i-1, pos(), want)
		}
	}
}
