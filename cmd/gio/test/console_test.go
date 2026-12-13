package main

import (
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"gioui.org/io/key"
)

// fm's console comes to the front while what fm runs writes there.
func TestConsole(t *testing.T) {
	dir := folder(t)
	stand(t, map[string]string{
		"f": "echo messages",
		"fzy": `list=$(cat); echo "fzy has $list" >/dev/tty; ` +
			`read pick </dev/tty; echo "$pick"`,
		"lint": `echo "lint $1 ${2##*/}"`, // short, for fm's side bar
	})
	s, v := framed(t, dir)
	r, until, _ := drive(v, image.Pt(1500, 800))
	fm := s.panes["fm"]
	front := func() string { // fm's slot: its console, or fm's row
		switch {
		case fm.term != nil && fm.term == fm.cons:
			return textOf(screen(fm.cons))
		case fm.acting:
			return "fm acting"
		}
		return cursor(&fm.app)
	}
	behind := func() string { return textOf(screen(fm.cons)) }
	logged := func() string { // m's log, its time left out
		b, _ := os.ReadFile(filepath.Join(os.Getenv("HOME"),
			".local/state/sys/log"))
		_, l, _ := strings.Cut(string(b), " ")
		return l
	}
	m := filepath.Join(dir, "messages")
	lint := "fzy has messages\nmessages\nlint -f messages\n[continue]"
	walk(t, until, []step{
		{"fm drawn", nil, front, "page"},
		{"f", types(r, "f"), front, "fzy has messages"},
		{"messages typed", entered(r, "messages"), front, "messages"},
		{"F", types(r, "F"), front, lint},
		{"return", send(r, press(key.NameReturn, 0)), front,
			"messages"},
		{"o", types(r, "o"), logged, "e " + m + "\n"},
		{"o, in front", nil, front, "messages"},
		{"o, behind", nil, behind, lint},
	})
}

// What o opens beside lives on after the frame, though fm's console hangs up.
func TestBeside(t *testing.T) {
	dir := folder(t)
	os.WriteFile(filepath.Join(dir, "arch.pdf"), nil, 0o644)
	said := filepath.Join(t.TempDir(), "pid")
	stand(t, map[string]string{
		"zathura": "echo $$ >" + said + "; exec sleep 30",
	})
	s, v := framed(t, dir)
	r, until, ended := drive(v, image.Pt(1500, 800))
	pid := func() int {
		b, _ := os.ReadFile(said)
		n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
		return n
	}
	t.Cleanup(func() {
		if n := pid(); n > 0 {
			syscall.Kill(n, syscall.SIGKILL)
		}
	})
	row := func() string { return cursor(&s.panes["fm"].app) }
	viewer := func() string {
		switch n := pid(); {
		case n == 0:
			return "no viewer"
		case syscall.Kill(n, 0) != nil:
			return "the viewer ended"
		}
		return "the viewer runs"
	}
	over := func() string {
		if ended() {
			return "the frame ended"
		}
		return "the frame runs"
	}
	gone := func() { // as the window goes, each pty closes
		for _, tabs := range s.tabs {
			for _, p := range tabs {
				if p.pty != nil {
					p.pty.Close()
				}
			}
		}
	}
	walk(t, until, []step{
		{"fm drawn", nil, row, "page"},
		{"j", types(r, "j"), row, "arch.pdf"},
		{"o", types(r, "o"), viewer, "the viewer runs"},
		{"q q", types(r, "qq"), over, "the frame ended"},
		{"the ptys closed", gone, viewer, "the viewer runs"},
	})
}
