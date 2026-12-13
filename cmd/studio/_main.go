// studio is sys's frame: the lens view (`doc/design/lens`), fm, and the
// terminals. The frame is a note read by its indent (outline.Text): its
// slots in the order they take room, laid out as a golden spiral, and
// under a slot the tabs that take turns in it. The same note lays out as
// tmux panes and in gio's window. The panes share only cur, which fm
// writes as its cursor moves, and a program reaches a slot or a tab by its
// name. Bare, studio lays the frame out; its verbs follow, by name:
//
//	studio [-n] [frame]              the frame in a tmux window: this
//	                                 one, around the shell alone in it,
//	                                 else a new one; -n prints its tmux
//	                                 commands, runs none
//	studio -w [thing]                the frame in gio's window, opened
//	                                 at thing: the running one, else a
//	                                 new one
//	studio close window pane         a pane of the frame ended: its hook
//	                                 runs it, and when the pane was the
//	                                 face, fm, the frame ends with it
//	studio hand text...              hand text to the shell, at its
//	                                 prompt: a middle click, p -a
//	studio panel [hide | show]       hide the panel, the terminals, or
//	                                 show it again; bare, turn it
//	studio read slot                 a slot's history and screen, as text
//	studio send slot text...         paste text into a slot, then enter
//	studio slots [frame]             the frame's slots as JSON, for a
//	                                 host that lays them out itself
//	studio tab [next | prev | number | name | close]
//	                                 turn the tabs of the slot it runs
//	                                 in, show one or end one; bare, say
//	                                 them
//	studio tab new [command...]      a terminal, a tab of the panel: a
//	                                 shell, or command
package main

import (
	"bytes"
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

	"sys/lib/outline"
	"sys/lib/palette"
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
