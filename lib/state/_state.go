// Package state is the files a window keeps in ~/.local/state/sys, on disk
// so that no reboot or sweep of /tmp takes them. A window's cur is the
// address the last verb, view or click was about, which `sh/c` keeps and
// fm, ed and the lens say. Its unsaved is the file ed holds unsaved, which
// fm's q reads, and its text is what ed holds of that file, which the lens
// reads in place of the file. Its unseen is the tabs out of sight, which
// its host says and sys/watch reads. gio's window, with no tmux to ask, has
// a socket too, where fr's verbs ask of the frame and are answered
// (Socket). Each file is written whole, and each but text holds one line.
package state

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

<<others>>
