// mode is a text's mode, the first word of ed's state.
func (a *app) mode() string {
	if len(a.state) == 0 {
		return ""
	}
	return a.state[0]
}
