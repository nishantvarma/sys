// add puts a tab on the desk that runs and is away, and says which (desk.Add).
func (s *host) add(text string, from desk.Run) (r desk.Run, err error) {
	r, err = s.edit(func(d *desk.Desk) (desk.Run, error) {
		return d.Add(text, from), nil
	})
	if err == nil {
		s.start(r)
	}
	return r, err
}
