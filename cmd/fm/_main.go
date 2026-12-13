// fm is a single-pane file manager: vim keys, a cursor remembered per
// folder, copy, cut, paste, link and clone, search, and zoxide. It hands
// opening and editing to the user's own tools.
package main

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/term"

	. "sys/lib/char"
	"sys/lib/outline"
	"sys/lib/state"
	"sys/lib/tty"
	"sys/lib/view"
	"sys/lib/watch"
)

func main() {
	// -s runs fm as a stream a host draws, else on the terminal. -v prints
	// what it can be asked.
	args, show := os.Args[1:], (*fm).run
	if len(args) > 0 && args[0] == "-v" {
		outline.Verbs(os.Stdout, verbs())
		return
	}
	if len(args) > 0 && args[0] == "-s" {
		show, args = (*fm).stream, args[1:]
	}
	m, err := newFM(args)
	if err == nil {
		err = show(m)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fm:", err)
		os.Exit(1)
	}
}

<<others>>
