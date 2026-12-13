// fr is sys's frame: the lens view (`doc/design/fr.md`), fm, and the
// terminals. The frame is a note read by its indent (outline.Text): its
// slots in the order they take room, laid out as a golden spiral, and
// under a slot the tabs that take turns in it. The same note lays out as
// tmux panes and in sys's window. The panes share only cur, which fm
// writes as its cursor moves, and a program reaches a slot or a tab by its
// name. Bare, fr lays the frame out, and its verbs are in 3-verbs, a file
// each (verbs).
package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	. "sys/lib/char"
	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/prompt"
	"sys/lib/state"
	"sys/lib/tabs"
)

func main() {
	args, do := os.Args[1:], openVerb
	if len(args) > 0 {
		if v, ok := verbs[args[0]]; ok {
			args, do = args[1:], v
		}
	}
	check(do(args))
}

<<others>>
