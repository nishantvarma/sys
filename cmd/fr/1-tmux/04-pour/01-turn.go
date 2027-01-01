// turn has a word do its work on the desk of a window, as it is now. It holds
// the desks meanwhile, so that words take turns.
func turn(id string, word func(h *host) error) error {
	return desk.Hold(id, func(d *desk.Desk) error {
		h, err := hostOf(id, d)
		if err != nil {
			return err
		}
		return word(h)
	})
}
