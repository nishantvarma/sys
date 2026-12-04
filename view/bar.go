package view

import (
	"sys/palette"
	"sys/tty"
)

// Bar is a slot's tab line, as gio's window draws one over a slot of tabs
// and tmux's border holds one (`studio/2-term/12-bar/01-bar.go`), w wide:
// each tab named in a chip from the left, two columns either side of its
// name, the one at on bold; and where each chip stands, the name a press
// there says. A chip that does not fit is left off. The grounds are its
// host's to give.
func Bar(names []string, on, w int) ([]Run, []Chip) {
	k := &ink{}
	var at []Chip
	for i, name := range names {
		c := "  " + printable(name) + "  "
		if k.w+tty.Width(c) > w {
			break
		}
		fg := palette.Soft
		if i == on {
			fg = palette.Fore
		}
		at = append(at, Chip{k.w, k.w + tty.Width(c), name})
		k.add(c, fg, "", i == on)
	}
	return k.clip(w).pad(w, "").runs, at
}

// Chip is where a press on the bar falls, from column From up to To,
// counted from 0, and the name a press there says.
type Chip struct {
	From, To int
	Name     string
}
