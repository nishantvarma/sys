// ol shows the thing at cur one way: its render, its parts as rows that
// fold, what git holds changed in its repository, the commits that made it,
// or what can be done to it (`doc/design/lens`). It runs as a tab of the
// frame's lens view, or alone in any terminal.
//
//	ol [-w | -s] [lens] [thing]   thing, else cur as it starts, seen as
//	                              the lens named, or with none the
//	                              render, Tab going to the diff and
//	                              back; -w in gio's window, -s down a
//	                              pipe to a host
//	ol -f [-w | -s] [lens] [thing]
//	                              the same, following cur, as fm -f
//	ol -p [lens] [thing]          the tree once, as text, a part a line
package main

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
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

	"sys/lib/outline"
	"sys/lib/picture"
	"sys/lib/state"
	"sys/lib/tty"
	"sys/lib/view"
	"sys/lib/watch"
)

func main() {
	if err := show(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ol:", err)
		os.Exit(1)
	}
}

<<others>>
