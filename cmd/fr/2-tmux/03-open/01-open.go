// open lays the frame out in dir, in a new tmux window or, given here, a
// shell alone in its window, around that pane.
func (f *frame) open(dir, here string) error {
	o := &opening{frame: f, dir: dir, here: here,
		panes: map[*slot]string{}}
	for _, do := range []func() error{o.window, o.hook, o.carve, o.trade,
		o.fill, o.keep, o.park} {
		if err := do(); err != nil {
			return err
		}
	}
	return nil
}
