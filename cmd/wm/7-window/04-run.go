// run draws the window, and again each time something comes, an event, the
// programs' news or another text of a desk, or is due (wake), till the desk
// ends or it is closed. It rests a little first, so a key and what a program
// makes of it are one picture, and a flood is few.
func (v *window) run() {
	watch.New(func() { v.s.events <- news{} },
		filepath.Dir(state.Path("desk", "none")))
	events := v.w.Events()
	for v.pic == nil { // its size, after the windows that are there
		v.take(<-events)
	}
	for v.draw(); !v.done; v.draw() {
		due := time.NewTimer(time.Until(v.next))
		select {
		case e, open := <-events:
			if !open {
				return
			}
			v.take(e)
		case n := <-v.s.events:
			v.hear(n)
		case <-due.C:
		}
		due.Stop()
		time.Sleep(5 * time.Millisecond)
	}
}
