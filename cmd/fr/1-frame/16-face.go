// face is the slot that runs fm; its end ends the frame.
func (f *frame) face() *slot {
	for _, s := range leaves(f.slots) {
		if w := strings.Fields(s.cmd); len(w) > 0 && w[0] == "fm" {
			return s
		}
	}
	return nil
}
