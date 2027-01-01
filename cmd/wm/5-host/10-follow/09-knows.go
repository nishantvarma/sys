// knows has a desk that is to change know what the window does of it
// (desk.Known), by the names that it has there.
func (s *host) knows(d *desk.Desk) {
	is := d.Heirs(s.desk)
	d.Room = s.desk.Room
	for _, p := range s.programs {
		if r, ok := is[p.run]; ok && p.eyed {
			d.Eyed = append(d.Eyed, r)
		}
	}
}
