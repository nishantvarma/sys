// Key is the next key. A new size and a Wake are keys too, RESIZE as tty names
// it, so the program draws again.
func (s *stream) Key() (Key, bool) {
	for {
		select {
		case <-s.wake:
			s.woken = true
			return Key{Name: tty.KResize}, true
		case m, ok := <-s.in:
			s.woken = false
			switch {
			case !ok:
				return Key{}, false
			case m.Key != nil:
				return *m.Key, true
			case m.Size != nil:
				s.w, s.h = m.Size.W, m.Size.H
				return Key{Name: tty.KResize}, true
			}
		}
	}
}
