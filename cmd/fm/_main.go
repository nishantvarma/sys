// fm is a single-pane file manager: vim keys, a cursor remembered per
// folder, copy, cut, paste, link and clone, search, and zoxide. It hands
// opening and editing to the user's own tools.
package main

import (
	"bytes"
	"fmt"
	"io"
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

	"sys/lib/outline"
	"sys/lib/state"
	"sys/lib/tty"
	"sys/lib/view"
	"sys/lib/watch"
)

func main() {
	// -w runs fm in a window and -s as a stream a host draws, else on the
	// terminal. -f follows cur, as ed -f does, which needs a wake when cur
	// changes: the terminal gives one and a host down a pipe can, but a
	// window cannot, so -f does not go with -w.
	args, mode, follows := os.Args[1:], "", false
	for len(args) > 0 {
		if args[0] == "-f" {
			follows = true
		} else if args[0] == "-w" || args[0] == "-s" {
			mode = args[0]
		} else {
			break
		}
		args = args[1:]
	}
	if follows && mode == "-w" {
		fmt.Fprintln(os.Stderr, "usage: fm [-w | -s] [path]\n"+
			"       fm [-s] -f [path]")
		os.Exit(1)
	}
	path, row := here() // with no argument, fm opens on cur
	if len(args) > 0 {
		path, row = args[0], false
	}
	m, err := newFM(path, row, follows)
	switch {
	case err == nil && mode == "-w":
		err = m.window()
	case err == nil && mode == "-s":
		err = m.stream()
	case err == nil:
		err = m.run()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "fm:", err)
		os.Exit(1)
	}
}

<<others>>
