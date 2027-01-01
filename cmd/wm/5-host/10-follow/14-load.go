// unread is the text that s.over has for one that could not be read: no text.
const unread = "\x00"

// load reads the desk's text. Under a window manager a person has no other
// window to mend that from, and one that comes must have a place. So while it
// cannot be read, laid or written the desk is held: it is what it was here, or
// at the start what every desk begins as, or a terminal where sys's own files
// are at fault. Words change it here alone then (hold), till another text
// stands there that can be read.
func (s *host) load() (*desk.Desk, error) {
	d, err := desk.Load("none")
	if !s.manages {
		return d, err
	}
	if err == nil {
		_, err = d.Lay(s.w, s.h)
	}
	if err == nil && (s.held == nil || d.String() != s.over) {
		s.held, s.stuck = nil, nil
		return d, nil
	}
	if err != nil {
		s.stuck, s.over = err, unread
	}
	if s.held == nil {
		if s.held = s.desk; len(s.desk.Runs()) == 0 {
			if s.held, err = desk.File(""); err != nil {
				s.held, _ = desk.Read("shell  $SHELL"+NL, "")
			}
		}
	}
	return s.held.Copy()
}
