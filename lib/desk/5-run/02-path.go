// Path is a run's name after its group's, view/read, as $FR has it.
func (r Run) Path() string {
	if r.Group == "" || r.Name == "" {
		return r.Group + r.Name
	}
	return r.Group + "/" + r.Name
}
