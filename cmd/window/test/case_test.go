package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// arch is arch.txt, a text and not a note: a line, a part under it, what
// it says and to what, and a line naming messages.
var arch = text("work  on one tree",
	"  programs  fm moves, ed types, the lens sees", "    → cur  its row",
	"    → tree  typed", "  tree  files, down to a note's parts",
	"see messages")

// figure is messages, a note: doc/design/view.md's messages as a picture, with
// fm in the program's lane saying draw to term, in the view's lane.
var figure = text("messages", "", "program", "  fm", "    → term  draw",
	"view", "  term")

// folder is the case the tests carry, sys's design in small: page, an
// empty folder, and arch.txt and messages.
func folder(t *testing.T) string {
	dir := t.TempDir()
	os.Mkdir(filepath.Join(dir, "page"), 0o755)
	os.WriteFile(filepath.Join(dir, "arch.txt"), []byte(arch), 0o644)
	os.WriteFile(filepath.Join(dir, "messages"), []byte(figure), 0o644)
	return dir
}

// committed makes dir a git repository with all it holds committed.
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
