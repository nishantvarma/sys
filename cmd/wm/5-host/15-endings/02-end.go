// end has what is to close ask its windows to (closes). Of a tab or a group it
// asks none where one there cannot be asked, and says so. The desk asks those
// that can be, and the rest keep it.
func (s *host) end(r desk.Run) {
	e := &ending{run: r, in: s.within(r), asked: map[*other]bool{},
		by: time.Now().Add(2 * time.Second)}
	for _, o := range e.in {
		if !o.By.Closes && r != (desk.Run{}) {
			e.why = s.stays(o)
		}
	}
	s.endings = append(s.endings, e)
}
