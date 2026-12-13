// pastePrimary pastes X's primary selection, what was selected last, where
// typing goes: the pane with the eye, wherever the pointer is, as st does. gio
// reads the clipboard alone, so xclip reads this one, apart, for the program
// it asks may be slow, and it comes back as news (handle).
func (s *studio) pastePrimary() {
	p := s.order[s.eye]
	go func() {
		s.events <- news{p: p, paste: tty.Get(tty.Primary)}
	}()
}
