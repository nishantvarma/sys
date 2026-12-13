// Package view is the outline drawn on a terminal: fm's rows, the lens's
// render, and the tab line over a pane. It lays a folder out as rows and moves
// the cursor among what it shows, telling the program only where it landed
// (`doc/design/view.md:/Who holds what/`). It draws on the whole terminal, or
// hands its lines to a host that has none (Lines), and knows which node each
// cell shows, for a click to name (At).
package view

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	. "sys/lib/char"
	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/tty"
)

<<others>>
