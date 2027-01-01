// Is is whether two runs are of one name, whatever runs for it.
func (r Run) Is(o Run) bool { return r.Path() == o.Path() }
