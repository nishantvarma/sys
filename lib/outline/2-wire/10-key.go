// Key reads the next key. A new size is a key too, RESIZE as tty names it,
// so the program draws again.
func (s *stream) Key() (Key, bool) {
	for {
		var m msg
		if s.in.Decode(&m) != nil {
			return Key{}, false
		}
		switch {
		case m.Key != nil:
			return *m.Key, true
		case m.Size != nil:
			s.w, s.h = m.Size.W, m.Size.H
			return Key{Name: tty.KResize}, true
		}
	}
}
