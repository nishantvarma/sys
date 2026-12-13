// ed is a modal editor of a single buffer, with one selection by design:
// ed has no multiple cursors.
//
// Each folder has an order, which says where a new chunk goes:
//
//	1-buffer    the text, the ends of a selection, the file; then how the
//	            text is read, kept for undo, and changed
//	2-motion    by how far: a rune, the line, a word, a paragraph, a match
//	3-mode      normal, insert, the keys both have, then the verbs said
//	4-view      as outline.View has its methods, and the mouse last
//	5-editor    the selection read, then set; what ed asks, and follows
//	6-commands  as normalKeys has them, and then what they share
//	7-loop      as ed runs: it starts, takes a key, does it, draws, ends
package main

import (
	"cmp"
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

	. "sys/lib/char"
	"sys/lib/format"
	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/prompt"
	"sys/lib/state"
	"sys/lib/tty"
	"sys/lib/watch"
)

func main() {
	// -s runs ed as a stream a host draws, else on the terminal. With no
	// file ed edits what cur names, and follows it. +line is how an
	// address arrives from outside. -v prints what ed can be asked.
	args, line, show := os.Args[1:], 0, (*editor).run
	if len(args) > 0 && args[0] == "-v" {
		outline.Verbs(os.Stdout, verbs())
		return
	}
	if len(args) > 0 && args[0] == "-s" {
		show, args = (*editor).stream, args[1:]
	}
	if len(args) > 0 && strings.HasPrefix(args[0], "+") {
		line, _ = strconv.Atoi(args[0][1:])
		args = args[1:]
	}
	path := ""
	if len(args) > 0 {
		path = args[0]
	}
	e, err := newEditor(path, line, len(args) == 0)
	if err == nil {
		err = show(e)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ed:", err)
		os.Exit(1)
	}
}

<<others>>
