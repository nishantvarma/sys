package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	. "sys/lib/char"
)

// note is the case carried through, doc/design/view.md in its own words, as
// ol's tests have it (`cmd/ol/test/case_test.go:/const note/`): a title, and a
// section of a paragraph and a row.
const note = `view: a program and its view

Messages
  plain data, a line each
  to the view  draw, ask
`

// frame is fr's own (`cmd/fr/frame`), each program a stand-in that
// says its slot and waits: the lens view, its edit and its render; fm,
// the face; and the shell, the panel.
const frame = `fr: the lens view, fm, and the terminals
view
  edit   sh -c 'echo in $FR edit; exec cat'
  render   sh -c 'echo in $FR render; exec cat'
fm         fm
shell
`

// What held says of a slot of the frame: the view with a tab shown, and the
// panel with its one shell.
const (
	edit   = `*edit render [edit render] top "in view edit"`
	render = `edit *render [edit render] top "in view render"`
	shell  = "*%2 [2 +] bottom"
)

// laid is frame as held says it once laid out.
var laid = slots("fm", shell, edit)

// slots is what held says of the frame: the slot with the eye, fm as laid, and
// what the shell's and the view's show.
func slots(eye, shell, view string) string {
	return text("eye: "+eye, `fm: *fm top "in fm"`, "shell: "+shell,
		"view: "+view)
}

// memory runs c and m from bin in work, a folder of the canonical note, with
// no tmux, so that cur is the window none's.
type memory struct{ home, bin, work string }

func newMemory(t *testing.T) memory {
	needs(t, "9")
	m := memory{t.TempDir(), t.TempDir(), t.TempDir()}
	scripts(t, m.bin, "c", "m")
	plant(t, m.work, map[string]string{"note": note,
		"build": text("#!/bin/sh")})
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
			strings.HasPrefix(v, "FR")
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

// said is what a program printed, without its last newline.
func (m memory) said(t *testing.T, args ...string) string {
	return strings.TrimSuffix(m.run(t, args...), NL)
}

// ended is how a program ended, which may be a failure: what it printed,
// what it said on stderr and its exit status, a line each.
func (m memory) ended(t *testing.T, args ...string) string {
	t.Helper()
	c := m.command(args...)
	var errs strings.Builder
	c.Stderr = &errs
	out, err := c.Output()
	if _, failed := err.(*exec.ExitError); err != nil && !failed {
		t.Fatal(err)
	}
	return lines("out: "+strings.TrimSuffix(string(out), NL),
		"err: "+strings.TrimSuffix(errs.String(), NL),
		fmt.Sprint("status: ", c.ProcessState.ExitCode()))
}

// failed is ended of a program that printed nothing and said why.
func failed(why string) string {
	return lines("out: ", "err: "+why, "status: 1")
}

// kinds is the memory in git, with note, note:4, build, view, a link to it,
// a name ending in a bracket and one with a blank, and HEAD to name.
func kinds(t *testing.T) memory {
	m := newMemory(t)
	plant(t, m.work, map[string]string{
		"view/README": text("view: a program and its view"),
		"notes(1)":    note, "my note": note})
	link := filepath.Join(m.work, "dirlink")
	if err := os.Symlink("view", link); err != nil {
		t.Fatal(err)
	}
	m.run(t, "git", "init", "-q")
	m.run(t, "git", "add", ".")
	m.run(t, "git", "-c", "user.name=t", "-c", "user.email=t@t", "commit",
		"-qm", "the folder")
	return m
}

// typed is a sentence as a prompt runs it, what it says going to a terminal
// and not into a pipe.
func typed(sentence string) string {
	return "script -qec '" + sentence + "' /dev/null | tr -d '\\r'"
}
