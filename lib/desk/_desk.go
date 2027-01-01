// Package desk is the text of a screen: names, what each stands for, and the
// shape they are poured into. A name with names under it is a group, those are
// its tabs, and the desk is the outermost group, so one function lays them all
// (inside). The hosts, sys's window and tmux, and the filter lay read a text,
// lay it in a room and change it by this, and only show what comes of it.
//
// One text, and beside it where its groups stand in 100x40 letters:
//
//	= work
//	fm                   2,1 18x37    a name alone is its own text
//	view  = read         23,1 75x24   of its tabs it shows read
//	  edit  ed
//	  read  ol read
//	shell                23,26 75x12  and of terminals as many as fit
//	  1  $SHELL
//
// work names a shape, _ | (_*2 / (_>80+))*4. It stands with the names that all
// desks share, where a pattern is a kind: *.md has what every group has whose
// text fits it, * what they all have, and desk what the desk has.
package desk

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	. "sys/lib/char"
	"sys/lib/state"
	"sys/lib/tty"
)

<<others>>
