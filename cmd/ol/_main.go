// ol shows the thing at cur one way: its render, its parts as rows that
// fold, what git holds changed in its repository, the commits that made it,
// or what can be done to it (`doc/design/lens.md`). It runs as a tab of the
// frame's lens view, or alone in any terminal.
//
//	ol [-s] [lens] [thing]   thing, and stay on it, or with none cur, and
//	                         go where it goes; seen as the lens named, or
//	                         with none the render, Tab going to the diff
//	                         and back; -s down a pipe to a host
//	ol -p [lens] [thing]     the tree once, as text, a part a line
//	ol -v [lens]             what it can be asked, a verb a line
package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	. "sys/lib/char"
	"sys/lib/format"
	"sys/lib/outline"
	"sys/lib/state"
	"sys/lib/tty"
	"sys/lib/view"
	"sys/lib/watch"
)

func main() {
	// -p prints ol's tree once, -s runs ol as a stream a host draws, and
	// -v prints what it can be asked; with none it is on the terminal.
	show, args := (*lensing).run, []string{}
	for _, a := range os.Args[1:] {
		switch a {
		case "-p":
			show = (*lensing).print
		case "-s":
			show = (*lensing).stream
		case "-v":
			show = (*lensing).tell
		default:
			args = append(args, a)
		}
	}
	l, err := newLensing(args)
	if err == nil {
		err = show(l)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ol:", err)
		os.Exit(1)
	}
}

<<others>>
