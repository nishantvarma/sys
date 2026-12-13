package main

import (
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"

	"gioui.org/io/key"
)

// fm's console comes to the front while what fm runs writes there.
func TestConsole(t *testing.T) {
	stand(t, map[string]string{
		"f": "echo messages",
		"fzy": `list=$(cat); echo "fzy has $list" >/dev/tty; ` +
			`read pick </dev/tty; echo "$pick"`,
		"lint": `echo "lint $1 ${2##*/}"`, // short, for fm's side bar
	})
	h := framed(t, folder(t))
	fm := h.pane("fm")
	front := func() string { // fm's slot: its console, or fm's row
		switch {
		case fm.term != nil && fm.term == fm.cons:
			return textOf(screen(fm.cons))
		case fm.acting:
			return "fm acting"
		}
		return h.row()
	}
	behind := func() string { return textOf(screen(fm.cons)) }
	lint := lines("fzy has messages", "messages", "lint -f messages",
		"[continue]")
	h.walk([]step{
		{"fm drawn", nil, front, "page"},
		{"f", h.types("f"), front, "fzy has messages"},
		{"messages typed", h.entered("messages"), front, "messages"},
		{"F", h.types("F"), front, lint},
		{"return", h.hit(key.NameReturn, 0), front, "messages"},
		{"w, which asks", h.types("w"), front, "messages"},
		{"n", h.types("n"), front, "messages"},
		{"o", h.types("o"), h.seen, viewEye},
		{"o, in front", nil, front, "messages"},
		{"o, behind", nil, behind, lint},
	})
}

// What o opens beside lives on after the frame, though fm's console hangs up.
func TestBeside(t *testing.T) {
	dir := folder(t)
	os.WriteFile(filepath.Join(dir, "arch.pdf"), nil, 0o644)
	file, said := said(t)
	stand(t, map[string]string{
		"zathura": "echo $$ >" + file + "; exec sleep 30",
	})
	h := framed(t, dir)
	pid := func() int {
		n, _ := strconv.Atoi(said())
		return n
	}
	t.Cleanup(func() {
		if n := pid(); n > 0 {
			syscall.Kill(n, syscall.SIGKILL)
		}
	})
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
		if h.ended {
			return "the frame ended"
		}
		return "the frame runs"
	}
	gone := func() { // as the window goes, each pty closes
		for _, tabs := range h.s.tabs {
			for _, p := range tabs {
				if p.pty != nil {
					p.pty.Close()
				}
			}
		}
	}
	h.walk([]step{
		{"fm drawn", nil, h.row, "page"},
		{"j", h.types("j"), h.row, "arch.pdf"},
		{"o", h.types("o"), viewer, "the viewer runs"},
		{"q", h.types("q"), over, "the frame ended"},
		{"the ptys closed", gone, viewer, "the viewer runs"},
	})
}
