// fr shows a desk (`lib/desk/README.md`): fm, the lens and the terminals, in
// groups, as one text has them (`lib/desk/_desk.go`). It is how they are
// reached by name, too. They share only cur, which fm writes as its cursor
// moves.
//
// Two hosts show a desk. fr -w opens sys's window, and a word of fr is said to
// that (2-verbs/03-ask). In tmux no process of fr stays, and each word is done
// there, on the desk's window and panes (1-tmux).
package main

import (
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

	"golang.org/x/sys/unix"

	. "sys/lib/char"
	"sys/lib/desk"
	"sys/lib/look"
	"sys/lib/prompt"
	"sys/lib/state"
	"sys/lib/tree"
	"sys/lib/tty"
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
