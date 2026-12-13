// Package watch says when files change in the folders it watches, through
// inotify. A program that follows cur, as ed -f does, watches the folder
// cur is kept in, and wakes when anyone writes it.
package watch

import (
	"fmt"
	"os"
	"slices"

	"golang.org/x/sys/unix"
)

<<others>>
