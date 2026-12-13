// told is the environment tmux gives a program of slot s: its slot, $FR
// (state.Slot), and its window, $FR_WINDOW, which stays its window when its
// tab is out of sight in another (state.Pane). A shell is told nothing, so
// that what runs from it is in no frame.
func told(s *slot, w window) []string {
	return []string{"-e", "FR=" + s.name, "-e", "FR_WINDOW=" + w.id}
}
