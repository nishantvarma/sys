// act is a change of the desk's text, which says where the eye may go then.
type act func(*desk.Desk) (desk.Run, error)

// edit does an act (knows), and follows it. Where the text is not to be had,
// under a window manager, it does that on the desk as it is here (hold).
func (s *host) edit(do act) (at desk.Run, err error) {
	var no error
	does := func(d *desk.Desk) error {
		s.knows(d)
		s.desk.By = d.By // as do leaves it
		at, no = do(d)
		return no
	}
	if s.held == nil {
		err = desk.Edit("none", does)
	}
	if s.manages && (s.held != nil || err != nil && no == nil) {
		err = s.hold(does, err)
	}
	s.follow()
	return at, err
}
