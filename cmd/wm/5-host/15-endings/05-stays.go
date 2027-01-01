// stays is why a window is there yet, and the command that ends its program: a
// kill that it can hear where it could not be asked, and the last one where it
// was.
func (s *host) stays(o *other) error {
	name, why, how := o.name(), "is still there", "kill -9"
	if o.of != nil {
		name = s.desk.Called(o.of.run)
	}
	if !o.By.Closes {
		why, how = "cannot be asked to close", "kill"
	}
	end := ""
	if n := o.By.Process; n != 0 {
		end = fmt.Sprintf("; %s %d ends it, with all it holds", how, n)
	}
	return fmt.Errorf("%%%s %s%s", name, why, end)
}
