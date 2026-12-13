// told is the environment of a frame's program: its slot, $STUDIO
// (state.Slot), and its window, $STUDIO_WINDOW, for one that starts out of
// sight (state.Pane). A shell is told nothing, so that what runs from it
// is in no frame.
func told(slot, win, cmd string) []string {
	if cmd == "" {
		return nil
	}
	return []string{"STUDIO=" + slot, "STUDIO_WINDOW=" + win}
}
