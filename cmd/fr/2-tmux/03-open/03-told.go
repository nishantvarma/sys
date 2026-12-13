// told is the environment of a frame's program: its slot, $FR
// (state.Slot), and its window, $FR_WINDOW, which stays its window when its
// tab is out of sight in another (state.Pane). A shell is told nothing, so
// that what runs from it is in no frame.
func told(slot, win, cmd string) []string {
	if cmd == "" {
		return nil
	}
	return []string{"FR=" + slot, "FR_WINDOW=" + win}
}
