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
