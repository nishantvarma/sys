// draw makes a picture: what else has come, the news and then the input, and a
// drag held past an edge (pull), and what comes of them, a line for a window
// that came too (seats), and an end for what is to close (closes); and the
// pointer goes where the eye went, unless a click sent it, for then the hand
// has the pointer. It takes only what had come when it began, so a shell that
// writes without end cannot starve the pictures. Once the picture is there the
// keys go where the eye is (release), and then who said a word hears what came
// of it (answer).
func (v *window) draw() {
	for range len(v.s.events) {
		v.hear(<-v.s.events)
	}
	for range len(v.w.Events()) {
		v.take(<-v.w.Events())
	}
	if h := v.hand; h != nil && h.moved {
		v.s.follow()
	}
	v.next = time.Now().Add(time.Hour) // if nothing asks for less (wake)
	v.pull()
	till := time.Now().Add(10 * time.Millisecond)
	for v.s.seats() {
		if time.Now().After(till) { // the rest after this picture
			v.wake(till)
			break
		}
	}
	v.s.closes()
	for _, e := range v.s.endings {
		v.wake(e.by)
	}
	if v.s.quits() {
		v.wake(time.Now().Add(50 * time.Millisecond))
		v.done = v.done || v.s.ended()
	}
	v.s.unsee()             // the news and the input are what change it
	if v.s.rang && v.away { // a person here has seen what rang
		v.w.Alert()
	}
	v.s.rang = false
	if p := v.s.eye; p != v.eyed {
		// at first the eye has not moved
		if v.eyed != nil && !v.clicked {
			v.warp(p)
		}
		v.eyed, v.struck = p, time.Now()
	}
	v.clicked = false
	v.paint()
	v.w.Draw(v.pic, v.slots)
	v.release(false)
	v.w.Shape(v.pointer())
	for _, reply := range v.s.replies {
		reply()
	}
	v.s.replies = nil
}
