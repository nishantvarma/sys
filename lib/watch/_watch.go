// Package watch wakes a program as files change in the folders it watches,
// through inotify. One that follows cur, as ed does, watches the folder cur is
// kept in, and wakes its view (tree.View) when anyone writes it, on a desk
// only while it is in sight (New).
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
