// run draws the window, and again each time something comes, an event or the
// programs' news, or is due (wake), till the frame ends or it is closed. It
// rests a little first, so a key and what a program makes of it are one frame,
// and a flood is few.
func (v *window) run() {
	events := v.w.Events()
	v.take(<-events) // its size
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
