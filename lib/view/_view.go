// Package view is the outline drawn on a terminal: fm's rows, the lens's
// render, and the tab line over a pane. It lays a folder out as rows and moves
// the cursor among what it shows, telling the program only where it landed
// (`doc/design/view:/Who holds what/`). It draws on the whole terminal, or on
// a region a host gives it, and knows which node each cell shows, for a click
// to name (At).
package view

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"sys/lib/outline"
	"sys/lib/palette"
	"sys/lib/picture"
	"sys/lib/tty"
)

<<others>>
