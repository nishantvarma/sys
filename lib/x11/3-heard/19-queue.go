// queue hands the caller the events, and keeps without a bound those that it
// has not taken: a listener that waited for it would hear no key, and so
// nothing would end a hold (holds).
func (x *window) queue() {
	defer close(x.out)
	for q, open := []win.Event(nil), true; open || len(q) > 0; {
		var out chan win.Event
		var next win.Event
		if len(q) > 0 {
			out, next = x.out, q[0]
		}
		in := x.events
		if !open {
			in = nil
		}
		select {
		case e, is := <-in:
			if open = is; is {
				q = append(q, e)
			}
		case out <- next:
			q = q[1:]
		}
	}
}
