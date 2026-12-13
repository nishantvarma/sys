// ed is a modal editor of a single buffer, with one selection by design:
// ed has no multiple cursors.
package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/state"
	"sys/lib/tty"
	"sys/lib/watch"
)

func main() {
	// -w runs ed in a window, and -s in a stream that a host draws; with
	// neither, ed runs on the terminal. -f chases cur (chase), and with no
	// file ed edits what cur names. A chase needs a wake when cur changes,
	// which a window cannot give, so -f does not go with -w. +line is how
	// an address arrives from outside. A line past the end clamps.
	args, line, view, chasing := os.Args[1:], 0, "", false
	for len(args) > 0 {
		if args[0] == "-f" {
			chasing = true
		} else if args[0] == "-w" || args[0] == "-s" {
			view = args[0]
		} else {
			break
		}
		args = args[1:]
	}
	if len(args) > 0 && strings.HasPrefix(args[0], "+") {
		line, _ = strconv.Atoi(args[0][1:])
		args = args[1:]
	}
	if len(args) == 0 && !chasing || chasing && view == "-w" {
		fmt.Fprintln(os.Stderr, "usage: ed [-w | -s] [+line] file\n"+
			"       ed [-s] -f [+line] [file]")
		os.Exit(1)
	}
	// in a frame's slot ed keeps the window's unsaved file (mark) and its
	// text file (share)
	slot := state.Slot()
	path, curf, at, unsaved, text := "", "", "", "", ""
	if chasing || slot != "" {
		win, _ := state.Pane()
		if chasing {
			curf = state.Path("cur", win)
			at = state.Read(curf)
		}
		if slot != "" {
			unsaved = state.Path("unsaved", win)
			text = state.Path("text", win)
		}
	}
	if len(args) > 0 {
		path = args[0]
	} else if p, l, ok := outline.Note(at); ok {
		path = p
		if line == 0 {
			line = l
		}
	}
	b, err := load(path)
	if err == nil {
		e := newEditor(b)
		e.curf, e.chased, e.unsaved, e.text = curf, at, unsaved, text
		e.slot = slot
		if unsaved != "" {
			// the files a killed ed left go now, and this ed's go
			// as it ends
			os.Remove(unsaved)
			os.Remove(text)
			hangup(unsaved, text)
		}
		if chasing && path == "" {
			e.msg = "cur names nothing ed edits"
		}
		if line > 0 {
			e.place(pos{line - 1, 0})
		}
		switch view {
		case "-w":
			err = e.window()
		case "-s":
			err = e.stream()
		default:
			err = e.run()
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ed:", err)
		os.Exit(1)
	}
}

<<others>>
