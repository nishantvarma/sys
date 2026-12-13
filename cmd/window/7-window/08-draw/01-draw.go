// draw makes a frame: what else has come, the news and then the input, and a
// drag held past an edge (pull), then the picture, and the pointer goes where
// the eye went. It takes only what had come when it began, so a shell that
// writes without end cannot starve the frames.
func (v *window) draw() {
	for range len(v.s.events) {
		v.hear(<-v.s.events)
	}
	for range len(v.w.Events()) {
		v.take(<-v.w.Events())
	}
	v.next = time.Now().Add(time.Hour) // if nothing asks for less (wake)
	v.pull()
	v.s.unsee()             // the news and the input are what change it
	if v.s.rang && v.away { // a person here has seen what rang
		v.w.Alert()
	}
	v.s.rang = false
	v.paint()
	v.w.Draw(v.pic)
	_, on := v.chip(v.at)
	v.w.Hand(on != "")
	if p := v.s.order[v.s.eye]; p != v.eyed {
		if v.eyed != nil { // on the first frame, the eye has not moved
			v.warp(p)
		}
		v.was, v.eyed, v.struck = v.eyed, p, time.Now()
	}
}
