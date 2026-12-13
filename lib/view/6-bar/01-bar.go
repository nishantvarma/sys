// Bar is a slot's tab line, w wide, as gio's window draws one and tmux's
// border holds one (`cmd/studio/2-term/12-bar/01-bar.go`): each tab named in a
// chip from the left, the one at on bold, and where each chip stands, for a
// press to name. A chip that does not fit is left off. The host gives the
// grounds.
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
