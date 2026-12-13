package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// note is the case carried through, doc/design/view.md in its own words, as
// little of it as a lens needs: a title, and a section of a paragraph and
// a row.
const note = `view: a program and its view

Messages
  plain data, a line each
  to the view  draw, ask
`

// copied is a change to note, a word more on line 5, as a shell makes it.
const copied = `
	sed -i "s/draw, ask/draw, ask, copy/" note
`

// view is doc/design/view.md as /outline leaves a file, a folder: its README,
// entries numbered where the order is the idea, a folder where an idea is
// two, and a file that starts with a dot, which no list shows.
var view = map[string]string{
	"README":           text("view: a program and its view"),
	"01-messages":      text("plain data, a line each"),
	"02-holds/program": text("the data and the cursor"),
	"02-holds/view":    text("how it shows"),
	".draft":           text("a draft"),
}

// term is the terminal's view as code, a file of each kind: Go, with a
// method after a func; Python, with a docstring, a def and a class; a
// script; and a program built beside them.
var term = map[string]string{
	"term.go": `package term

// Term is a view on the terminal.
type Term struct{}

func New() *Term { return &Term{} }

func (t *Term) Draw() {
	return
}
`,
	"term.py": `"""term: a view on the terminal.

A program says what to show.

A view draws it, and hands
back what was done.

Kinds, never looks.
"""


def draw(tree):
    pass


class Term:
    width = 80

    def key(self):
        pass
`,
	"show": text("#!/bin/sh", "exec ol -s"),
	"term": "\x7fELF\x00",
}

// folder is a new folder of this name, holding these files; one that starts
// #! is made to run.
func folder(t *testing.T, name string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), name)
	os.Mkdir(dir, 0o755)
	for name, text := range files {
		p, mode := filepath.Join(dir, name), os.FileMode(0o644)
		if strings.HasPrefix(text, "#!") {
			mode = 0o755
		}
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// sys is the case as a repository of that name, the note and its program in
// one commit, which an origin beside it has too. A commit is made by one name
// at one time, here and by the lens, whatever the person's git config says, so
// that its hash is the same in every run.
func sys(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "t")
		t.Setenv("GIT_"+who+"_EMAIL", "t@t")
		t.Setenv("GIT_"+who+"_DATE", "2026-12-13T00:00:00Z")
	}
	top := folder(t, "sys", map[string]string{"note": note,
		"program": text("the data and the cursor")})
	sh(t, top, `
		git init -q -b main
		git add .
		git commit -qm "the folder"
		git init -q -b main --bare ../origin
		git remote add origin ../origin
		git push -q -u origin main`)
	return top
}

// dirty is sys with a change of each kind: note's unstaged, program's staged,
// and view untracked. All of it is stamped an hour ago, the files first, so
// that neither git nor the lens takes any of it for new, and reads it again.
func dirty(t *testing.T) string {
	t.Helper()
	top := sys(t)
	sh(t, top, copied+`
		echo "the data, the cursor and the selection" >program
		echo "how it shows" >view
		touch -d "1 hour ago" note program view
		git add program
		touch -d "59 minutes ago" . $(find .git)`)
	return top
}

// merged is sys over time: a commit on a branch, copy; one on main, which
// origin has too; and copy merged into main, which origin has not.
func merged(t *testing.T) string {
	t.Helper()
	top := sys(t)
	sh(t, top, "git checkout -qb copy"+copied+`
		git commit -qam "note: copy"
		git checkout -q main
		echo "the data, the cursor and the selection" >program
		git commit -qam "program: the selection"
		git push -q
		git merge -q --no-ff -m "merge: copy" copy`)
	return top
}
