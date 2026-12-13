// Package watch says when files change in the folders it watches, through
// inotify. A program that follows cur, as ed does, watches the folder
// cur is kept in, and wakes when anyone writes it, in a frame only while its
// tab is in sight (New).
package watch

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"

	"sys/lib/state"
)

<<others>>
