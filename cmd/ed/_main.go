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
	"sync"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/prompt"
	"sys/lib/state"
	"sys/lib/tty"
	"sys/lib/watch"
)

func main() {
	// -s runs ed in a stream that a host draws, else on the terminal. With
	// no file ed edits what cur names, and chases it (chase). +line is how
	// an address arrives from outside. A line past the end clamps. -v
	// prints what ed can be asked.
	args, line, show := os.Args[1:], 0, (*editor).run
	if len(args) > 0 && args[0] == "-v" {
		outline.Verbs(os.Stdout, said())
		return
	}
	if len(args) > 0 && args[0] == "-s" {
		show, args = (*editor).stream, args[1:]
	}
	if len(args) > 0 && strings.HasPrefix(args[0], "+") {
		line, _ = strconv.Atoi(args[0][1:])
		args = args[1:]
	}
	chasing := len(args) == 0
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
			// what a killed ed left goes now, and this ed's goes
			// as it ends
			lose(unsaved, text)
			hangup(unsaved, text)
		}
		if chasing && path == "" {
			e.msg = "cur names nothing ed edits"
		}
		if line > 0 {
			e.place(pos{line - 1, 0})
		}
		err = show(e)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ed:", err)
		os.Exit(1)
	}
}

<<others>>
