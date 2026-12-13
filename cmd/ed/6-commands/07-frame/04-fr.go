// fr is a run of fr with args. It is told the slot, which a host down a pipe,
// such as sys's window, has no pane to say.
func (e *editor) fr(args ...string) *exec.Cmd {
	c := exec.Command("fr", args...)
	c.Env = append(os.Environ(), "FR="+e.slot)
	return c
}
