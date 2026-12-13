// Package state is the files a window keeps in ~/.local/state/sys, on disk
// so that no reboot or sweep of /tmp takes them: a folder for each kind, as
// `doc/design/state.md` lists them, and in it a file for each window, written
// whole. A file that points holds one line (Read, Write); a text, or a list,
// is put there as it is (Put). sys's window, with no tmux to ask, has a socket
// too, where fr's verbs ask of the frame and are answered (Socket).
package state

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	. "sys/lib/char"
)

<<others>>
