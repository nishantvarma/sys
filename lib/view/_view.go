// Package view is the outline drawn on a terminal: fm's rows, and a lens's. It
// lays a folder out as rows and moves the cursor among what it shows, telling
// the program only where it landed (`doc/design/view.md:/Who holds what/`). It
// draws on the whole terminal, or hands its lines to a host that has none
// (Lines), and knows which node each cell shows, for a click to name (At).
package view

import (
	"cmp"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	. "sys/lib/char"
	"sys/lib/look"
	"sys/lib/tree"
	"sys/lib/tty"
)

<<others>>
