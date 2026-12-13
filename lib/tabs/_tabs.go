// Package tabs is what the words that turn a frame's tabs mean, as fr tab
// takes them and as a press on a tab line says them (`doc/design/fr.md`). Each
// host of the frame, fr in tmux and gio's window, says what its frame
// holds to Turn, which says what to do, and carries it out its own way.
package tabs

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

<<others>>
