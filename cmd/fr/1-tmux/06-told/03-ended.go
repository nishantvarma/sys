// ended takes the end of what a pane ran, as the window does
// (`cmd/wm/5-host/07-handle/04-died.go`): it stays as it last looked. But
// a terminal of yours takes its line with it, and one out of sight that said
// nothing goes. The first group that is fm, ed or ol itself ends the desk; but
// with unsaved work that was a crash, and the desk stays and says so.
func (h *host) ended(p *pane) error {
	unsaved := state.Unsaved(h.id)
	switch {
	case !p.dead: // it was started again
		return nil
	case desk.Terminal(p.run.Text):
		if _, err := h.does("close", "", p.run); err != nil {
			return err
		}
	case h.desk.Ends(p.run, tree.Views.MatchString):
		if len(unsaved) > 0 {
			return fmt.Errorf("%s ended while ed holds %s unsaved",
				p.run.Group, strings.Join(unsaved, " "))
		}
		h.ends = true
	case !p.seen && p.mute:
		p.run = desk.Run{} // and so it is killed (keep)
	default:
		return nil
	}
	return h.pour(desk.Run{})
}
