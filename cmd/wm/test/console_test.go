package main

import (
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
)

// fm's console comes to the front while what fm runs writes there.
func TestConsole(t *testing.T) {
	stand(t, map[string]string{
		"f": "echo messages",
		"fzy": `list=$(cat); echo "fzy has $list" >/dev/tty; ` +
			`read pick </dev/tty; echo "$pick"`,
		"lint": `echo "lint $1 ${2##*/}"`, // short, for fm is narrow
	})
	h := opened(t, folder(t), work)
	fm := h.on("fm")
	front := func() string { // in fm's group: its console, or fm's row
		switch {
		case fm.term != nil && fm.term == fm.cons:
			return fm.read()
		case fm.acting:
			return "fm acting"
		}
		return h.row()
	}
	behind := func() string {
		return (&program{term: fm.cons}).read()
	}
	lint := lines("fzy has messages", "messages", "lint -f messages",
		"[continue]")
	h.walk([]step{
		{"fm drawn", nil, front, "page"},
		{"f", h.types("f"), front, "fzy has messages"},
		{"messages typed", h.entered("messages"), front, "messages"},
		{"F", h.types("F"), front, lint},
		{"return", h.hit("ENTER"), front, "messages"},
		{"w, which asks", h.types("w"), front, "messages"},
		{"n", h.types("n"), front, "messages"},
		{"o", h.types("o"), h.seen, viewEye},
		{"o, in front", nil, front, "messages"},
		{"o, behind", nil, behind, lint},
	})
}

// What o opens beside lives on after the desk, though fm's console hangs up.
func TestBeside(t *testing.T) {
	dir := folder(t)
	os.WriteFile(filepath.Join(dir, "arch.pdf"), nil, 0o644)
	file, said := said(t)
	stand(t, map[string]string{
		"zathura": "echo $$ >" + file + "; exec sleep 30",
	})
	h := opened(t, dir, work)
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
		if h.v.done {
			return "the desk ended"
		}
		return "the desk is there"
	}
	gone := func() { // as the window goes, each pty closes
		for _, p := range h.s.programs {
			if p.pty != nil {
				p.pty.Close()
			}
		}
	}
	h.walk([]step{
		{"fm drawn", nil, h.row, "page"},
		{"j", h.types("j"), h.row, "arch.pdf"},
		{"o", h.types("o"), viewer, "the viewer runs"},
		{"q", h.types("q"), over, "the desk ended"},
		{"the ptys closed", gone, viewer, "the viewer runs"},
	})
}
