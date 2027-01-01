// outside is a command on the window's desk (state.Outside).
func outside(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.Env, c.Stderr = state.Outside(), os.Stderr
	return c
}
